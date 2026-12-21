package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

type pingerPalsu struct{ err error }

func (p pingerPalsu) Ping(context.Context) error { return p.err }

func TestHealth(t *testing.T) {
	kasus := []struct {
		nama  string
		store any
		siap  bool
		path  string
		want  int
	}{
		{"healthz selalu 200 selama proses hidup", pingerPalsu{}, true, "/healthz", 200},
		{"healthz tetap 200 walau database mati", pingerPalsu{errors.New("putus")}, true, "/healthz", 200},
		{"readyz siap", pingerPalsu{}, true, "/readyz", 200},
		{"readyz 503 kalau database mati", pingerPalsu{errors.New("putus")}, true, "/readyz", 503},
		{"readyz 503 saat sedang shutdown", pingerPalsu{}, false, "/readyz", 503},
		// store tanpa Ping (mis. MemoryStore) dianggap siap
		{"readyz store tanpa Ping", struct{}{}, true, "/readyz", 200},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			var siap atomic.Bool
			siap.Store(k.siap)
			mux := http.NewServeMux()
			daftarkanHealth(mux, k.store, &siap)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, httptest.NewRequest("GET", k.path, nil))

			if rec.Code != k.want {
				t.Errorf("status = %d, ingin %d", rec.Code, k.want)
			}
		})
	}
}
