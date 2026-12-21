# Perubahan dari A8 ke A9

Endpoint dan perilaku API **tidak berubah**. Yang berubah: data tidak lagi hilang saat server mati.

## Infrastruktur (di luar folder ini)
| Yang baru | Isi |
|---|---|
| `docker-compose.yml` | service `db` (Postgres 17, volume `pg-data`, healthcheck), variabel `DATABASE_URL` dan `TEST_DATABASE_URL` untuk service `go` |
| `db/init.sql` | membuat database `belajar_test` (terpisah dari data aplikasi) |
| `Makefile` | `make db`, `db-down`, `db-reset`, `psql` |
| `go.mod` | dependensi `github.com/jackc/pgx/v5` (v5.8.0; versi lebih baru butuh Go 1.25) |

## Kode
| Yang berubah | A8 | A9 |
|---|---|---|
| Penyimpanan | `MemoryStore` | `PostgresStore` (`MemoryStore` tetap ada, flag `-memori`) |
| Interface `Store` | `Cari(id) (Todo, bool)` | `Cari(ctx, id) (Todo, error)`: **ctx di depan, error di belakang** |
| "Tidak ketemu" | `bool` | `ErrNotFound` dari Store |
| `Service` | menerjemahkan `bool` jadi `ErrNotFound` | hanya meneruskan `ctx` dan error |
| `Handler` | memanggil service tanpa ctx | memanggil dengan `r.Context()` |
| Concurrency | `Mutex` di Store | tidak perlu: `pgxpool` aman untuk banyak goroutine, Postgres yang mengunci |
| `main.go` | merakit memori | memilih Store, menyambung + `Ping` + migrasi tabel |
| Test | unit test saja | + **integration test** `postgres_test.go` (database sungguhan) |

Yang **tidak** berubah sama sekali: validasi (`validasi`), `middleware/`, `RapikanErrorMux`, format error.

Cari komentar `// BARU:` di `todo/store.go`, `todo/postgres.go`, `main.go`.
