package main

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

// pinger adalah interface kecil: "bisa dicek apakah masih hidup".
// PostgresStore memilikinya, MemoryStore tidak. Kita periksa lewat type assertion (materi 07).
type pinger interface {
	Ping(ctx context.Context) error
}

func tulisStatus(w http.ResponseWriter, kode int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kode)
	json.NewEncoder(w).Encode(map[string]string{"status": status})
}

// daftarkanHealth memasang dua endpoint yang dipakai penyedia infrastruktur
// (Docker, Kubernetes, load balancer) untuk memantau aplikasi:
//
//	/healthz : "proses ini hidup?"            -> kalau gagal, proses di-restart
//	/readyz  : "siap menerima request?"       -> kalau gagal, request dialihkan ke instance lain
func daftarkanHealth(mux *http.ServeMux, store any, siap *atomic.Bool) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		tulisStatus(w, http.StatusOK, "hidup")
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		// BARU: siap.Load() dibaca dari goroutine request, sedangkan siap.Store(false)
		// ditulis dari goroutine shutdown. Dua goroutine, satu variabel: itu sebabnya
		// atomic.Bool (bukan bool biasa; bool biasa = data race).
		if !siap.Load() {
			tulisStatus(w, http.StatusServiceUnavailable, "sedang mematikan diri")
			return
		}
		if p, ok := store.(pinger); ok {
			ctx, batal := context.WithTimeout(r.Context(), 2*time.Second)
			defer batal()
			if err := p.Ping(ctx); err != nil {
				tulisStatus(w, http.StatusServiceUnavailable, "database tidak tersedia")
				return
			}
		}
		tulisStatus(w, http.StatusOK, "siap")
	})
}
