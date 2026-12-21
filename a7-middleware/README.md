# A7 - Middleware

## Skenario
Server mulai terasa seperti produk sungguhan, tapi: kita tidak tahu request apa
yang masuk, kalau ada panic klien hanya melihat koneksi putus, dan 404/405 dari
`ServeMux` berupa teks biasa sementara error lain JSON. Semua itu urusan
**semua request**, bukan satu handler. Tempatnya: middleware.

## Menjalankan
```bash
make dev p=a7-middleware
```
```bash
curl -i http://localhost:8080/todos/2
curl -i http://localhost:8080/todos/99
curl -i http://localhost:8080/tidak-ada
curl -i -X POST http://localhost:8080/todos/2
curl -i http://localhost:8080/panic
curl -i http://localhost:8080/todos
```
Lihat dua tempat: terminal server (log tiap request, dengan ID) dan header
`X-Request-Id` di response `curl -i`. ID di keduanya sama.

## Konsep
| Konsep | Penjelasan |
|---|---|
| middleware | function `func(next http.Handler) http.Handler`: membungkus handler lain |
| `next.ServeHTTP(w, r)` | meneruskan ke lapisan berikutnya (seperti `next()` di Express) |
| kode sebelum dan sesudah `next` | sebelum = saat request masuk, sesudah = saat response keluar |
| urutan rantai | yang ditulis pertama paling luar; urutan memengaruhi hasil |
| `context` per request | `r.Context()` membawa nilai (ID) ke semua lapisan tanpa mengubah tanda tangan function |
| wrapper `ResponseWriter` | embedding + menimpa `WriteHeader` untuk mengintip status code |
| `recover()` | hanya bekerja di dalam `defer`; menangkap panic jadi response 500 |
| interface kecil | `penangkap` cukup punya 3 method untuk menjadi `http.ResponseWriter` |

## Bandingkan
| | Express | NestJS | Laravel | Go |
|---|---|---|---|---|
| Pasang middleware | `app.use(fn)` | `consumer.apply(...)` / interceptor | `Kernel`/`bootstrap` | `Rantai(h, mw1, mw2)` |
| Lanjutkan | `next()` | `next.handle()` | `$next($request)` | `next.ServeHTTP(w, r)` |
| Tangkap error | error middleware `(err,req,res,next)` | ExceptionFilter | `Handler::render` | `Recover` (`defer` + `recover`) |
| Data per request | `req.id = ...` | request scope | `$request->attributes` | `context.WithValue` |

## Rusakkan (eksperimen)
1. Tukar urutan di `main.go`: taruh `middleware.Recover` **sebelum** `middleware.Logging`. Lalu `curl /panic`. Apa status yang tercatat di log, dan kenapa berbeda?
2. Taruh `middleware.RequestID` **paling akhir** di daftar. Apa yang muncul di log di tempat ID? (kosong: ID belum ada saat Logging berjalan)
3. Hapus `Recover` dari rantai, lalu `curl -i /panic`. Apa yang diterima klien? Apakah server mati? (periksa `curl /todos` sesudahnya)
4. Di `RapikanErrorMux`, ganti `mux.ServeHTTP(w, r)` pada route yang cocok menjadi `h.ServeHTTP(w, r)`. Coba `curl /todos/2`. Kenapa jadi 400? (`PathValue` diisi oleh `mux.ServeHTTP`, bukan oleh `mux.Handler`.)
5. Di `Logging`, hapus penimpaan `WriteHeader` pada `perekamStatus`. Status apa yang tercatat untuk 404? (selalu 200: perekam tidak pernah tahu)

## Tugas kecil
Tambah middleware `CORS` sederhana: set header `Access-Control-Allow-Origin: *`
untuk semua response, dan jawab request `OPTIONS` langsung dengan 204 tanpa
meneruskan ke `next`. Pasang di rantai `main.go`. Pikirkan: di posisi mana
(sebelum/sesudah `Recover`) sebaiknya diletakkan, dan kenapa?

## Cek paham
1. Kenapa `Logging` bisa mencatat status code, padahal handler yang menentukannya?
2. Kenapa `RequestID` harus di luar `Logging`?
3. Apa gunanya `context` dibanding menambah parameter `id` ke setiap function?
4. Kenapa `Recover` tidak bisa menangkap panic dari goroutine lain yang dibuat handler?
