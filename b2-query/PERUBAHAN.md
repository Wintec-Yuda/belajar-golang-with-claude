# Perubahan dari B1 ke B2

Hanya `GET /v1/todos` yang berubah. Auth dan CRUD lainnya sama.

| Yang berubah | B1 | B2 |
|---|---|---|
| Parameter | `limit`, `offset`, `selesai` | + `q` (cari judul), `sort` |
| `meta` | `has_more` | + `total` |
| `has_more` | ambil satu baris ekstra | dihitung dari `total` |
| `Repository.List` | `(items, error)` | `(items, total, error)` |
| Query | `ORDER BY id` | kolom dari allowlist, + `id` sebagai penentu kedua |
| Migrasi | 001 | + `002_index_urutan.sql` |
| Tabel | `b1_*` | `b2_*` (akun B1 tidak terbawa) |
| File baru | - | `seed.sh` (25 todo contoh) |

Cari komentar `// BARU:` di `todo/` dan `002_index_urutan.sql`.
