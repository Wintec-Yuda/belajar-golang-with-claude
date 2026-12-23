# B5 - Deploy

## Skenario
API jalan di laptop. Sekarang dijalankan seperti di server: image kecil, HTTPS,
database tertutup, rahasia di luar kode, hidup lagi kalau crash.

## Susunan
```
internet -> caddy (HTTPS, 8443) -> api (tanpa port keluar) -> db (tanpa port keluar)
```

## Menjalankan
```bash
make deploy
```
Pertama kali, `env.sh` membuat `b5-deploy/.env` berisi password dan `JWT_SECRET` acak.
File itu tidak di-commit.
```bash
curl -k https://localhost:8443/readyz
```
`-k` karena sertifikat lokal dibuat sendiri oleh Caddy.
```bash
make deploy-ps
```
```bash
make deploy-logs
```
```bash
make deploy-down
```
`deploy-down` menghapus container, data database tetap ada di volume.

## Konsep
| Konsep | Di file |
|---|---|
| multi-stage build | `Dockerfile`: compiler tidak ikut ke image akhir (sekitar 20 MB) |
| cache layer | `go.mod` disalin sebelum kode |
| versi di binary | `-ldflags "-X main.version=..."`, tercetak di log `mulai` |
| healthcheck tanpa shell | `/api healthcheck` memanggil `/readyz` |
| urutan start | `depends_on: condition: service_healthy` |
| graceful shutdown | `stop_grace_period` lebih lama dari waktu shutdown aplikasi |
| rahasia | `.env`, bukan di kode atau image |
| reverse proxy | `Caddyfile`, mengurus HTTPS |
| IP di belakang proxy | `TRUST_PROXY`, hanya entri terakhir `X-Forwarded-For` |
| migrasi | dijalankan server saat start, dijaga advisory lock |
| CI | `.github/workflows/ci.yml`: test otomatis setiap push |

## Ke server asli (VPS)
Belum dicoba di proyek ini. Garis besarnya:

1. Sewa VPS, pasang Docker, git, dan make. Buka hanya port 22, 80, 443.
2. Arahkan DNS domain ke IP server.
3. `git clone`, lalu `sh b5-deploy/env.sh`.
4. Di `b5-deploy/.env`: `DOMAIN=api.domainmu.com`, tambah `HTTP_PORT=80` dan `HTTPS_PORT=443`.
5. `make deploy`. Update berikutnya: `git pull && make deploy`.

## Yang belum ada
| Belum | Kenapa penting |
|---|---|
| backup database | volume hilang = data hilang |
| monitoring dan alert | tahu server mati sebelum user mengeluh |
| deploy tanpa jeda | ada beberapa detik putus saat container diganti |
| rollback migrasi | kembali ke kode lama tidak mengembalikan skema |

Backup sederhana:
```bash
docker compose -f b5-deploy/compose.yml --env-file b5-deploy/.env exec -T db pg_dump -U app app > backup.sql
```

## Rusakkan (eksperimen)
1. `docker kill b5-api-1`, lalu `make deploy-ps`. Apa yang terjadi? Bandingkan dengan `docker stop`.
2. Matikan database (`docker stop b5-db-1`), lalu panggil `/healthz` dan `/readyz`.
3. Ubah satu file `.go`, `make deploy` lagi. Langkah build mana yang `CACHED`?
4. `docker exec b5-api-1 sh`. Kenapa gagal?

## Tugas kecil
Tambah route `GET /version` yang mengembalikan versi yang sedang jalan.
