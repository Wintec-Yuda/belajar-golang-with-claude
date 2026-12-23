# B2 - Pagination, filter, pencarian, sorting

## Skenario
User sudah punya ratusan todo. Mereka ingin mencari, mengurutkan, dan tahu ada
berapa halaman.

## Menjalankan
```bash
make db
make dev p=b2-query/cmd/api
```
Terminal lain, isi data contoh:
```bash
sh b2-query/seed.sh
```
Salin baris `TOKEN=...` yang tercetak ke terminal, lalu:
```bash
curl "localhost:8080/v1/todos?limit=5&offset=5" -H "Authorization: Bearer $TOKEN"
curl "localhost:8080/v1/todos?q=belajar&sort=-dibuat_pada" -H "Authorization: Bearer $TOKEN"
curl "localhost:8080/v1/todos?sort=password_hash" -H "Authorization: Bearer $TOKEN"
make test p=b2-query a="-race"
```

## Parameter
| Parameter | Contoh | Bawaan |
|---|---|---|
| `limit` | 1 sampai 100 | 20 |
| `offset` | 40 | 0 |
| `selesai` | `true` / `false` | semua |
| `q` | `belajar` | tanpa pencarian |
| `sort` | `judul`, `-dibuat_pada` | `id` |

## Konsep
| Konsep | Penjelasan |
|---|---|
| allowlist kolom urut | `$1` hanya untuk **nilai**; nama kolom harus disambung, jadi hanya dari daftar tetap |
| penentu urutan kedua | `ORDER BY judul, id`: tanpa `id`, baris bernilai sama bisa berpindah halaman |
| escape `LIKE` | `%` dan `_` dari user harus dicari apa adanya |
| `count(*)` terpisah | total tetap benar walau halaman kosong; bisa selisih sedikit kalau data berubah di sela dua query |
| migrasi baru | skema yang sudah jalan diubah lewat file baru, bukan mengedit file lama |

## Batas cara ini
- `offset` besar makin lambat, karena database tetap melewati semua baris sebelumnya.
  Alternatifnya **keyset pagination** (`WHERE id > id_terakhir`).
- `ILIKE '%kata%'` tidak memakai index biasa. Untuk data besar: `pg_trgm` atau full-text search.
- `count(*)` juga mahal di tabel besar; banyak API cukup memberi `has_more`.

## Rusakkan (eksperimen)
1. `sort=judul`: kenapa `Belajar Go 12` muncul sebelum `Belajar Go 3`?
2. Di `postgres.go`, ganti `escapeLike.Replace(p.Q)` jadi `p.Q`, lalu jalankan test. Apa yang terjadi saat mencari `%`?
3. Tambahkan `"selesai"` ke `kolomUrut` di service saja, tanpa `urutanSQL`. Test mana yang gagal?
4. `make psql`, lalu `EXPLAIN SELECT * FROM b2_todos WHERE user_id = 1 ORDER BY dibuat_pada;`. Apakah index dipakai? (tabel kecil sering dibaca langsung)

## Tugas kecil
Tambah filter `dibuat_setelah=2026-12-01`. Pikirkan: di mana tanggal diurai, dan apa
jawaban server kalau formatnya salah?
