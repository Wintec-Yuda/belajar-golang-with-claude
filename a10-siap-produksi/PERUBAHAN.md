# Perubahan dari A9 ke A10

Endpoint todo dan lapisan `todo/`, `middleware/` **tidak berubah**. Yang berubah: cara aplikasi dinyalakan dan dimatikan.

| Yang berubah | A9 | A10 |
|---|---|---|
| Pengaturan | flag `-memori`, `os.Getenv` tersebar | package `config`: dibaca dari environment, divalidasi sekaligus, ada nilai bawaan |
| Salah konfigurasi | `log.Fatal` satu masalah | semua masalah dilaporkan sekaligus (`errors.Join`), program menolak start |
| Server | `http.ListenAndServe` (tanpa timeout) | `http.Server` dengan 4 timeout |
| Mematikan | Ctrl+C: proses mati seketika, request terputus | **graceful**: tunggu request aktif selesai (maks `SHUTDOWN_TIMEOUT`) |
| Menutup database | tidak pernah (pool dibiarkan) | `defer tutup()` pasti jalan, karena `main` hanya memanggil `run()` |
| Health check | tidak ada | `GET /healthz` (hidup?) dan `GET /readyz` (siap? memeriksa database) |
| Test | todo, middleware | + `config` (100%), `serve` (graceful), `health` |

## File baru
| File | Isi |
|---|---|
| `config/config.go` | `Load()`: PORT, STORE, DATABASE_URL, SHUTDOWN_TIMEOUT |
| `server.go` | `serve()`: goroutine + channel + `select` + `context` + `Shutdown` |
| `health.go` | `/healthz`, `/readyz`, interface `pinger`, `atomic.Bool` |
| `main.go` | `run()`, `signal.NotifyContext`, `http.Server`, `/lambat` untuk eksperimen |

## Environment yang dikenali
| Variabel | Bawaan | Arti |
|---|---|---|
| `PORT` | `8080` | port server |
| `STORE` | `postgres` | `postgres` atau `memory` |
| `DATABASE_URL` | (wajib untuk postgres) | alamat database; mengandung password, jangan dicetak |
| `SHUTDOWN_TIMEOUT` | `10s` | batas menunggu request aktif saat mati (`500ms`, `10s`, `1m`) |

Cari komentar `// BARU:` di `config/config.go`, `server.go`, `health.go`, `main.go`.
