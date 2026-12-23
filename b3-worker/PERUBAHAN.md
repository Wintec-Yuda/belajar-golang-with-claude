# Perubahan dari B2 ke B3

API tidak berubah. Saat register berhasil, server sekarang "mengirim email" di latar belakang.

| Yang berubah | B2 | B3 |
|---|---|---|
| Folder baru | - | `demo/`, `internal/worker/`, `internal/email/` |
| `auth.Service` | menyimpan user | + memanggil `Mailer.SendWelcome` |
| Shutdown | HTTP, lalu database | HTTP, **lalu habiskan antrean**, lalu database |
| Pengaturan | - | `WORKERS` (3), `QUEUE_SIZE` (100) |
| Tabel | `b2_*` | `b3_*` |

Cari komentar `// BARU:`.
