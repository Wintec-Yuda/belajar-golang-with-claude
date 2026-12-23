# Perubahan dari B3 ke B4

| Yang berubah | B3 | B4 |
|---|---|---|
| Login/register | bisa dicoba tanpa batas | 5 per menit per IP, lalu 429 |
| Request lain | tanpa batas | 10 per detik per IP, lonjakan 20 |
| Folder baru | - | `internal/ratelimit/`, `demo/` baru |
| `auth.Handler.Register` | `(mux)` | `(mux, limit)` |
| Pengaturan | - | `RATE_LIMIT`, `RATE_BURST`, `AUTH_PER_MINUTE` |
| Test baru | - | limiter, route dibatasi, timeout sampai database |
| Tabel | `b3_*` | `b4_*` |
| Dependensi | - | `golang.org/x/time/rate` |

Cari komentar `// BARU:`.
