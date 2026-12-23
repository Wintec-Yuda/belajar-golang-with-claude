// Package ratelimit membatasi jumlah request per klien.
package ratelimit

import (
	"context"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"belajar-golang/b5-deploy/internal/httpx"
)

type klien struct {
	ember    *rate.Limiter
	terakhir time.Time
}

// Limiter menyimpan SATU ember per klien. Map diakses banyak goroutine -> Mutex.
type Limiter struct {
	mu    sync.Mutex
	klien map[string]*klien
	laju  rate.Limit // token per detik
	burst int        // isi maksimal ember
	now   func() time.Time

	// BARU: true kalau di belakang SATU reverse proxy yang menulis X-Forwarded-For.
	PercayaProxy bool
}

func New(laju rate.Limit, burst int) *Limiter {
	return &Limiter{klien: map[string]*klien{}, laju: laju, burst: burst, now: time.Now}
}

// Allow mengambil satu token. Kalau habis, dikembalikan lama tunggunya.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	k := l.klien[key]
	if k == nil {
		k = &klien{ember: rate.NewLimiter(l.laju, l.burst)}
		l.klien[key] = k
	}
	k.terakhir = now

	r := k.ember.ReserveN(now, 1)
	if tunggu := r.DelayFrom(now); tunggu > 0 {
		r.CancelAt(now) // ditolak: token tidak jadi diambil
		return false, tunggu
	}
	return true, 0
}

func (l *Limiter) bersihkan(diam time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, k := range l.klien {
		if l.now().Sub(k.terakhir) > diam {
			delete(l.klien, key)
		}
	}
}

// Sweep membuang klien yang lama tidak muncul, agar map tidak tumbuh selamanya.
// Jalankan sebagai SATU goroutine seumur server (bukan worker pool). Berhenti saat ctx batal.
func (l *Limiter) Sweep(ctx context.Context, tiap, diam time.Duration) {
	ticker := time.NewTicker(tiap)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			l.bersihkan(diam)
		case <-ctx.Done():
			return
		}
	}
}

// Di belakang proxy, koneksi selalu datang dari IP proxy, sehingga semua orang berbagi
// satu jatah. Maka IP diambil dari X-Forwarded-For, TAPI hanya entri TERAKHIR (ditulis
// proxy kita; yang sebelumnya bisa dikarang klien), dan hanya kalau PercayaProxy.
func (l *Limiter) ip(r *http.Request) string {
	if l.PercayaProxy {
		semua := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if terakhir := strings.TrimSpace(semua[len(semua)-1]); terakhir != "" {
			return terakhir
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (l *Limiter) lolos(w http.ResponseWriter, r *http.Request) bool {
	ok, tunggu := l.Allow(l.ip(r))
	if !ok {
		// 429 + Retry-After: klien diberi tahu kapan boleh mencoba lagi.
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(tunggu.Seconds()))))
		httpx.Error(w, http.StatusTooManyRequests, "rate_limited", "terlalu banyak request, coba lagi nanti", nil)
	}
	return ok
}

// Middleware membatasi SEMUA request, kecuali health check.
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || l.lolos(w, r) {
			next.ServeHTTP(w, r)
		}
	})
}

// Route membatasi SATU route (dipakai untuk login dan register).
func (l *Limiter) Route(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if l.lolos(w, r) {
			next(w, r)
		}
	}
}
