package middleware

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// diamkanLog membuang output log selama test supaya hasil test tidak berisik
// (Recover mencatat stack panic). t.Cleanup mengembalikannya setelah test selesai.
func diamkanLog(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
}

func TestRecover_PanicJadi500JSON(t *testing.T) {
	diamkanLog(t)
	panikHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("sengaja")
	})
	rec := httptest.NewRecorder()

	// Kalau Recover tidak bekerja, panic di sini akan MEMATIKAN test ini.
	Recover(panikHandler).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != 500 {
		t.Errorf("status = %d, ingin 500", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "terjadi kesalahan") {
		t.Errorf("body = %q", rec.Body)
	}
}

func TestRequestID(t *testing.T) {
	var idDiHandler string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idDiHandler = IDDari(r.Context()) // dibaca dari context, seperti lapisan lain
	}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/", nil))
	idHeader := rec1.Header().Get("X-Request-ID")

	if idDiHandler == "" {
		t.Fatal("ID tidak ada di context")
	}
	if idDiHandler != idHeader {
		t.Errorf("ID di context %q != ID di header %q", idDiHandler, idHeader)
	}

	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest("GET", "/", nil))
	if rec2.Header().Get("X-Request-ID") == idHeader {
		t.Error("dua request mendapat ID yang sama")
	}
}

func TestRapikanErrorMux(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("id=" + r.PathValue("id")))
	})
	h := RapikanErrorMux(mux)

	kasus := []struct {
		nama       string
		method     string
		path       string
		wantStatus int
		wantIsi    string
		wantAllow  bool
	}{
		// TEST REGRESI: bug yang kita temukan di A7 (PathValue kosong, jadi 400).
		// Test ini menjaga agar bug itu tidak kembali.
		{"route cocok, PathValue terisi", "GET", "/todos/7", 200, "id=7", false},
		{"alamat salah jadi 404 JSON", "GET", "/tidak-ada", 404, `"error"`, false},
		{"method salah jadi 405 JSON + Allow", "POST", "/todos/7", 405, `"error"`, true},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(k.method, k.path, nil))

			if rec.Code != k.wantStatus {
				t.Errorf("status = %d, ingin %d", rec.Code, k.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), k.wantIsi) {
				t.Errorf("body = %q, ingin memuat %q", rec.Body, k.wantIsi)
			}
			if k.wantAllow && rec.Header().Get("Allow") == "" {
				t.Error("header Allow kosong")
			}
		})
	}
}

func TestRantai_UrutanEksekusi(t *testing.T) {
	var jejak []string
	tandai := func(nama string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				jejak = append(jejak, nama+":masuk")
				next.ServeHTTP(w, r)
				jejak = append(jejak, nama+":keluar")
			})
		}
	}
	inti := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jejak = append(jejak, "handler")
	})

	Rantai(inti, tandai("A"), tandai("B")).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))

	want := "A:masuk B:masuk handler B:keluar A:keluar"
	if got := strings.Join(jejak, " "); got != want {
		t.Errorf("urutan = %q, ingin %q", got, want)
	}
}
