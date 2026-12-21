# Bonus - CRUD dengan praktik siap produksi

Menyatukan materi Proyek A, ditambah hal yang belum dibahas.

## Struktur
```
a-bonus/
  cmd/api/main.go        titik masuk: hanya merakit
  internal/              hanya bisa diimport dari dalam a-bonus
    config/              pengaturan dari environment
    database/            pool koneksi + migrasi SQL (tertanam di binary)
    httpx/               JSON, middleware, health, graceful shutdown (tidak tahu soal todo)
    todo/                model, service, repository Postgres, handler
  Dockerfile             image produksi
```

## Menjalankan
```bash
make db
make dev p=a-bonus/cmd/api
```
```bash
curl -i -X POST localhost:8080/v1/todos -H 'Content-Type: application/json' -d '{"judul":"belajar"}'
curl -i 'localhost:8080/v1/todos?limit=10&offset=0&selesai=false'
curl -i -X PATCH localhost:8080/v1/todos/1 -H 'Content-Type: application/json' -d '{"selesai":true}'
curl -i -X PUT localhost:8080/v1/todos/1 -H 'Content-Type: application/json' -d '{"judul":"baru","selesai":false}'
curl -i -X DELETE localhost:8080/v1/todos/1
make test p=a-bonus a="-race -cover"
```
Image produksi (dari root repo):
```bash
docker build -f a-bonus/Dockerfile -t bonus-api .
docker run --rm --network golang_default -p 8080:8080 -e DATABASE_URL='postgres://belajar:belajar@db:5432/belajar?sslmode=disable' bonus-api
```
`sslmode=disable` dan password `belajar` hanya untuk laptop. Di produksi: TLS ke database (`sslmode=verify-full`) dan rahasia dari secret manager.

## Praktik yang dipakai

| Praktik | Kenapa |
|---|---|
| `cmd/` + `internal/` | titik masuk terpisah dari logika; `internal` mencegah import dari luar |
| interface `Repository` di sisi pemakai | mudah dites, mudah diganti |
| route `/v1` | perubahan besar tidak memutus klien lama |
| response `{"data"}` / `{"error":{code,message,fields}}` | klien punya satu format; `code` untuk program, `message` untuk manusia |
| list selalu berbatas (`limit` maks 100) | tabel besar tidak menghabiskan memori |
| `PUT` wajib lengkap, `PATCH` pakai pointer | membedakan "tidak dikirim" dari `false`/kosong |
| `UPDATE` tunggal dengan `COALESCE` | tidak ada jeda baca-tulis yang saling menimpa |
| validasi di service **dan** `CHECK` di database | pertahanan berlapis |
| body dibatasi 1 MB, field tak dikenal ditolak, wajib `Content-Type` JSON | input ketat |
| `int64` / `BIGINT`, id <= 0 ditolak | menutup temuan 500 di A9 |
| migrasi bernomor + advisory lock | skema terlacak; aman walau beberapa instance start bersamaan |
| `log/slog` JSON + request ID | log bisa dicari dan difilter |
| error 500 generik, detail hanya di log | tidak membocorkan isi sistem |
| timeout request lewat `context` + timeout `http.Server` | tidak ada request menggantung |
| graceful shutdown, `/healthz`, `/readyz` | deploy tanpa memutus request |
| image distroless, non-root, ~20 MB | permukaan serangan kecil; program kita menerima sinyal langsung |
| `govulncheck` | memeriksa celah keamanan dependensi |

Cek celah secara berkala:
```bash
docker compose run --rm go go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

## Yang BELUM ada (wajib sebelum dibuka ke publik)
| Belum | Catatan |
|---|---|
| Autentikasi dan otorisasi | siapa pun bisa mengubah semua todo (Proyek B1) |
| Rate limit | di aplikasi atau di gateway (B4) |
| HTTPS | biasanya di reverse proxy / load balancer |
| CORS | perlu kalau dipanggil browser dari domain lain |
| Metrics dan tracing | Prometheus / OpenTelemetry |
| CI | jalankan `vet`, `test -race`, `govulncheck` tiap push |

Untuk proyek besar, pertimbangkan alat migrasi (`goose`, `golang-migrate`) alih-alih buatan sendiri.
Untuk CRUD kecil, struktur selengkap ini bisa berlebihan.
