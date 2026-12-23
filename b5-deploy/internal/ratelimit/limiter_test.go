package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Waktu dipalsukan, jadi test tidak perlu time.Sleep.
func ujiLimiter(burst int) (*Limiter, *time.Time) {
	sekarang := time.Unix(1000, 0)
	l := New(1, burst)
	l.now = func() time.Time { return sekarang }
	return l, &sekarang
}

func TestHabisLaluTerisiLagi(t *testing.T) {
	l, sekarang := ujiLimiter(2)
	for i := range 2 {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d ditolak", i)
		}
	}
	// Ditolak berkali-kali tidak boleh memperpanjang hukuman.
	for range 5 {
		if ok, tunggu := l.Allow("a"); ok || tunggu != time.Second {
			t.Fatalf("ok=%v tunggu=%v", ok, tunggu)
		}
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Error("klien lain ikut terkena batas")
	}
	*sekarang = sekarang.Add(time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Error("belum terisi lagi setelah 1 detik")
	}
}

func TestBersihkan(t *testing.T) {
	l, sekarang := ujiLimiter(1)
	l.Allow("lama")
	*sekarang = sekarang.Add(time.Hour)
	l.Allow("baru")
	l.bersihkan(time.Minute)
	if _, ada := l.klien["lama"]; ada || len(l.klien) != 1 {
		t.Errorf("klien = %v", l.klien)
	}
}

// Bermakna dengan -race: 100 request bersamaan, tepat 10 yang lolos.
func TestBersamaan(t *testing.T) {
	l, _ := ujiLimiter(10)
	var lolos atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if ok, _ := l.Allow("a"); ok {
				lolos.Add(1)
			}
		})
	}
	wg.Wait()
	if lolos.Load() != 10 {
		t.Errorf("lolos = %d", lolos.Load())
	}
}

func TestMiddleware(t *testing.T) {
	l, _ := ujiLimiter(1)
	h := l.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	minta := func(path, addr, xff string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = addr
		req.Header.Set("X-Forwarded-For", xff)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := minta("/x", "1.1.1.1:5000", ""); rec.Code != 200 {
		t.Fatalf("pertama: %d", rec.Code)
	}
	// port lain dan header karangan tidak memberi jatah baru
	rec := minta("/x", "1.1.1.1:6000", "9.9.9.9")
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "1" {
		t.Errorf("kedua: %d Retry-After=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if rec := minta("/healthz", "1.1.1.1:5000", ""); rec.Code != 200 {
		t.Errorf("healthz ikut dibatasi: %d", rec.Code)
	}
}

func TestIPDiBelakangProxy(t *testing.T) {
	l, _ := ujiLimiter(1)
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.2:40000" // IP proxy
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 2.2.2.2")

	if got := l.ip(req); got != "10.0.0.2" {
		t.Errorf("tanpa percaya proxy: %s", got)
	}
	l.PercayaProxy = true
	if got := l.ip(req); got != "2.2.2.2" {
		t.Errorf("percaya proxy: %s, ingin entri terakhir", got)
	}
	req.Header.Del("X-Forwarded-For")
	if got := l.ip(req); got != "10.0.0.2" {
		t.Errorf("tanpa header: %s", got)
	}
}
