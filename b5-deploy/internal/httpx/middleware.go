package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

type Middleware func(http.Handler) http.Handler

// Chain: yang pertama ditulis berada paling luar.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type ctxKey struct{}

func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		rand.Read(b)
		id := hex.EncodeToString(b)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

type recorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *recorder) WriteHeader(code int) {
	if !r.wrote {
		r.status, r.wrote = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	r.wrote = true
	return r.ResponseWriter.Write(b)
}

// Unwrap agar http.ResponseController tetap bisa menjangkau writer asli.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Logging menulis log terstruktur (JSON): mudah dicari dan difilter di sistem log.
// Query string sengaja tidak dicatat (bisa berisi data sensitif).
func Logging(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			level := slog.LevelInfo
			switch {
			case rec.status >= 500:
				level = slog.LevelError
			case r.URL.Path == "/healthz" || r.URL.Path == "/readyz":
				level = slog.LevelDebug // health check sering sekali: jangan banjiri log
			}
			log.Log(r.Context(), level, "request",
				"request_id", RequestIDFrom(r.Context()), "method", r.Method,
				"path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(start).Milliseconds())
		})
	}
}

func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
			defer func() {
				p := recover()
				if p == nil {
					return
				}
				if p == http.ErrAbortHandler { // sinyal resmi "batalkan diam-diam"
					panic(p)
				}
				log.ErrorContext(r.Context(), "panic", "request_id", RequestIDFrom(r.Context()),
					"panic", p, "stack", string(debug.Stack()))
				if !rec.wrote { // jangan menimpa response yang sudah terkirim sebagian
					Error(rec, http.StatusInternalServerError, "internal", "terjadi kesalahan di server", nil)
				}
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// Timeout memberi batas waktu lewat context; query database ikut dibatalkan.
func Timeout(d time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

type discard struct {
	header http.Header
	status int
}

func (d *discard) Header() http.Header         { return d.header }
func (d *discard) Write(b []byte) (int, error) { return len(b), nil }
func (d *discard) WriteHeader(code int)        { d.status = code }

// Router membuat 404/405 bawaan ServeMux berformat JSON seperti error lain.
func Router(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // bukan h.ServeHTTP: PathValue diisi di sini
			return
		}
		d := &discard{header: http.Header{}}
		h.ServeHTTP(d, r)
		switch d.status {
		case http.StatusNotFound:
			Error(w, d.status, "route_not_found", "alamat tidak ditemukan", nil)
		case http.StatusMethodNotAllowed:
			w.Header().Set("Allow", d.header.Get("Allow"))
			Error(w, d.status, "method_not_allowed", "method tidak diizinkan", nil)
		default:
			mux.ServeHTTP(w, r)
		}
	})
}
