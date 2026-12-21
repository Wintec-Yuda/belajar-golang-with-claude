# A9 - Postgres

## Skenario
Server sudah rapi dan teruji, tapi data hilang tiap restart. Saatnya database sungguhan.
Kita membuat `PostgresStore` yang memenuhi interface `Store`, lalu menukarnya di `main.go`.

## Menjalankan
Postgres dinyalakan terpisah (materi lain tidak perlu database):
```bash
make db
```
Lalu server:
```bash
make dev p=a9-postgres
```
Coba `curl` seperti sebelumnya, lalu matikan server (Ctrl+C), nyalakan lagi, dan
`curl http://localhost:8080/todos`: **datanya masih ada**.

Melihat isi database langsung:
```bash
make psql
```
```sql
SELECT * FROM todos;
\q
```
Test (termasuk integration test ke Postgres):
```bash
make test p=a9-postgres a="-race -cover"
```
Perintah lain: `make db-down` (matikan, data tetap), `make db-reset` (hapus data).
Tanpa database: `make serve p=a9-postgres a="-memori"`.

## Konsep
| Konsep | Penjelasan |
|---|---|
| `pgxpool` | kumpulan koneksi yang dipakai ulang; aman untuk banyak goroutine |
| `Query` / `QueryRow` / `Exec` | banyak baris / satu baris / tanpa baris hasil |
| `Scan(&a, &b)` | menyalin kolom ke variabel, urutan = urutan di `SELECT` |
| placeholder `$1, $2` | nilai dikirim terpisah dari SQL: **mencegah SQL injection** |
| `RETURNING` | minta database mengembalikan hasil `INSERT`/`UPDATE` (mis. id baru) |
| `context.Context` ke database | query berhenti kalau klien memutus atau waktu habis |
| `pgx.ErrNoRows` -> `ErrNotFound` | error database diterjemahkan jadi error domain di Store |
| `defer rows.Close()` + `rows.Err()` | kembalikan koneksi ke pool; periksa error di tengah iterasi |
| interface berubah karena kebutuhan | memori tidak bisa gagal, database bisa: `error` dan `ctx` jadi wajib |
| unit vs integration test | fake (cepat, tanpa dunia luar) vs database sungguhan (menguji SQL-nya) |

## Bandingkan
| | NestJS (TypeORM/Prisma) | Laravel (Eloquent) | Go (pgx) |
|---|---|---|---|
| Query | `repo.find()` / `prisma.todo.findMany()` | `Todo::all()` | tulis SQL sendiri |
| Hasil ke objek | otomatis | otomatis | `Scan` manual |
| Parameter aman | otomatis | otomatis | `$1` placeholder, **kamu yang wajib memakainya** |
| Pool koneksi | dikelola library | dikelola Laravel | `pgxpool` |
| Migrasi | `migration:run` / `prisma migrate` | `php artisan migrate` | di sini `CREATE TABLE IF NOT EXISTS`; alat migrasi nanti |

Go tidak punya ORM bawaan. Banyak tim Go memilih menulis SQL langsung (sederhana, jelas
apa yang berjalan); sebagian memakai `sqlc` (SQL jadi kode Go) atau ORM seperti GORM.

## Rusakkan (eksperimen)
1. `make db-down`, lalu `curl -i http://localhost:8080/todos`. Status apa, apa pesan ke klien, dan apa yang tertulis di log server? Nyalakan lagi dengan `make db`, `curl` lagi **tanpa restart server**: apakah pulih?
2. `make psql`, lalu `INSERT INTO todos (judul) VALUES ('dari SQL');`. Apakah muncul di `GET /todos`? (data milik database, bukan milik server)
3. Di `postgres.go` fungsi `Tambah`, ganti query dengan menyambung string: `fmt.Sprintf("INSERT INTO todos (judul, selesai) VALUES ('%s', %t) RETURNING id", in.Judul, in.Selesai)` lalu jalankan test. Test mana yang gagal? (pgx kebetulan menolak dua perintah sekaligus; tapi kebiasaan menyambung string tetap berbahaya, mis. judul `x', true) --` bisa mengubah nilai lain.)
4. Hapus `ORDER BY id` dari `Daftar`. Ubah todo 1 lewat `PUT`, lalu `GET /todos`. Di mana todo 1 sekarang? (Postgres tidak menjamin urutan tanpa `ORDER BY`; baris yang di-update pindah ke akhir.)
5. `curl -i http://localhost:8080/todos/99999999999`. Kenapa 500, bukan 400 atau 404? Baca log servernya. (id melebihi batas kolom `int4`)
6. Ganti `RETURNING id` di `Tambah` dengan menghapusnya dan memakai `Exec`. Apa yang hilang? (id baru tidak diketahui)

## Tugas kecil
Perbaiki eksperimen 5: id yang tidak mungkin ada (misalnya lebih besar dari
2147483647) sebaiknya menjawab 404 atau 400, bukan 500. Pikirkan: di lapisan mana
perbaikannya sebaiknya diletakkan (handler `ambilID`, service, atau store)? Tulis
test untuk kasusnya.

## Cek paham
1. Kenapa interface `Store` harus diubah (tambah `ctx` dan `error`), padahal Service dan Handler hampir tidak berubah?
2. Kenapa `PostgresStore` tidak butuh `Mutex`, sedangkan `MemoryStore` butuh?
3. Apa itu SQL injection, dan apa yang mencegahnya di kode ini?
4. Apa bedanya unit test dengan `fakeStore` dan integration test di `postgres_test.go`, dan kenapa keduanya dibutuhkan?
5. Kalau database mati, apa yang diterima klien dan di mana detail error-nya muncul?
