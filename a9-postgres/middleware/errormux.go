package middleware

import "net/http"

// penangkap adalah http.ResponseWriter palsu: hanya mencatat status dan header,
// body dibuang. Lihat: untuk memenuhi interface cukup 3 method (materi 07).
type penangkap struct {
	header http.Header
	status int
}

func (p *penangkap) Header() http.Header         { return p.header }
func (p *penangkap) Write(b []byte) (int, error) { return len(b), nil }
func (p *penangkap) WriteHeader(code int)        { p.status = code }

// RapikanErrorMux membuat 404 dan 405 bawaan ServeMux (yang berupa teks biasa)
// menjadi JSON seperti error lainnya. Request yang cocok route langsung diteruskan.
func RapikanErrorMux(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" { // ada route yang cocok
			// PENTING: serahkan ke mux.ServeHTTP, bukan h.ServeHTTP. Nilai {id} (PathValue)
			// baru diisi oleh mux.ServeHTTP; mux.Handler hanya MENCARI handler.
			mux.ServeHTTP(w, r)
			return
		}

		// Tidak ada route cocok: biarkan mux "menjawab" ke penangkap untuk tahu
		// apakah ini 404 (alamat salah) atau 405 (method salah).
		p := &penangkap{header: http.Header{}, status: http.StatusOK}
		h.ServeHTTP(p, r)

		switch p.status {
		case http.StatusNotFound:
			KirimError(w, http.StatusNotFound, "alamat tidak ditemukan")
		case http.StatusMethodNotAllowed:
			w.Header().Set("Allow", p.header.Get("Allow"))
			KirimError(w, http.StatusMethodNotAllowed, "method tidak diizinkan untuk alamat ini")
		default: // misalnya redirect pembersihan path: teruskan apa adanya
			mux.ServeHTTP(w, r)
		}
	})
}
