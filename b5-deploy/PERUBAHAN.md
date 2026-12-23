# Perubahan dari B4 ke B5

| Yang berubah | B4 | B5 |
|---|---|---|
| Menjalankan | `make dev` | `make deploy` (caddy + api + db) |
| File baru | - | `compose.yml`, `Caddyfile`, `env.sh`, `.github/workflows/ci.yml` |
| Binary | - | mode `healthcheck`, versi tercetak saat start |
| IP klien | dari koneksi | dari proxy kalau `TRUST_PROXY=true` |
| Tabel | `b4_*` | `b5_*` |

Kode aplikasi lainnya sama. Cari komentar `BARU:`.
