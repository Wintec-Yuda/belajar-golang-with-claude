// Package middleware berisi pembungkus handler yang berlaku untuk SEMUA request.
//
// Perbandingan:
//
//	Express : app.use((req, res, next) => { ...; next() })
//	NestJS  : NestMiddleware / Interceptor / ExceptionFilter
//	Laravel : Middleware (handle($request, Closure $next))
//	Go      : function yang menerima http.Handler dan mengembalikan http.Handler
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

// BARU: bentuk middleware di Go. Terima handler "berikutnya", kembalikan handler baru
// yang membungkusnya. Memanggil next.ServeHTTP(w, r) sama dengan next() di Express.
type Middleware func(next http.Handler) http.Handler

// BARU: Rantai membungkus h dengan semua middleware.
// Urutan penulisan = urutan eksekusi: yang PERTAMA ditulis berada paling LUAR.
func Rantai(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// ---------- 1. Request ID (dan context) ----------

// BARU: tipe kunci khusus agar tidak bentrok dengan package lain yang juga memakai context.
type kunciCtx struct{}

// IDDari mengambil ID request dari context. Kosong jika tidak ada.
func IDDari(ctx context.Context) string {
	id, _ := ctx.Value(kunciCtx{}).(string)
	return id
}

// RequestID memberi tiap request sebuah ID unik. ID disimpan di context (agar bisa
// dibaca lapisan mana pun yang punya r.Context()) dan dikirim balik di header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 4)
		rand.Read(b)
		id := hex.EncodeToString(b)

		// BARU: context.WithValue membuat context baru yang membawa nilai.
		// r.WithContext membuat salinan request dengan context itu (request asli tidak berubah).
		ctx := context.WithValue(r.Context(), kunciCtx{}, id)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ---------- 2. Logging ----------

// BARU: pembungkus ResponseWriter untuk MENGINTIP status code.
// Embedding (materi 06): semua method http.ResponseWriter diwarisi otomatis,
// kita hanya menimpa WriteHeader.
type perekamStatus struct {
	http.ResponseWriter
	status int
}

func (p *perekamStatus) WriteHeader(code int) {
	p.status = code
	p.ResponseWriter.WriteHeader(code)
}

// Logging mencatat satu baris per request: id, method, path, status, durasi.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		rec := &perekamStatus{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r) // handler asli berjalan di sini

		// Kode di bawah jalan SETELAH handler selesai.
		log.Printf("[%s] %s %s -> %d (%s)",
			IDDari(r.Context()), r.Method, r.URL.Path, rec.status, time.Since(mulai))
	})
}

// ---------- 3. Recover ----------

// Recover menangkap panic dari handler mana pun. Tanpa ini, panic hanya mematikan
// request itu (net/http menangkapnya) tapi klien mendapat koneksi putus tanpa jawaban.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// BARU: defer + recover (materi 08). recover() hanya bekerja di dalam defer.
		defer func() {
			if p := recover(); p != nil {
				log.Printf("[%s] PANIC: %v\n%s", IDDari(r.Context()), p, debug.Stack())
				KirimError(w, http.StatusInternalServerError, "terjadi kesalahan di server")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// KirimError menulis error dalam format JSON yang seragam.
// (Sengaja mirip kirimError di package todo; nanti bisa dipusatkan.)
func KirimError(w http.ResponseWriter, status int, pesan string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": pesan})
}
