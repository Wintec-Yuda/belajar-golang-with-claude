# A5 - CRUD lengkap dan data race

## Skenario
Dua hal sekaligus:
1. Melengkapi CRUD: ubah (`PUT`) dan hapus (`DELETE`).
2. Masalah yang **tidak ada di Node.js**: di Go, tiap request berjalan di
   goroutine sendiri dan benar-benar berjalan **bersamaan**. Slice `todos`
   dipakai semua request, jadi harus dijaga.

## Menjalankan
```bash
make dev p=a5-crud
```
```bash
curl -i -X PUT http://localhost:8080/todos/1 -d '{"judul":"Judul baru","selesai":true}'
curl -i -X PUT http://localhost:8080/todos/99 -d '{"judul":"x"}'
curl -i -X DELETE http://localhost:8080/todos/2
curl -i -X DELETE http://localhost:8080/todos/2
curl -i http://localhost:8080/todos
```
Perhatikan: `DELETE` yang berhasil menjawab **204** tanpa body, `DELETE` kedua 404.

## Melihat data race dengan mata sendiri
Langkah 1, server aman (dengan Mutex), dibantu race detector:
```bash
make serve-race p=a5-crud
```
Terminal lain, tembak 200 request, 20 sekaligus:
```bash
sh a5-crud/beban.sh
```
Terminal server tidak menampilkan `DATA RACE`. Itu kondisi yang benar.

Langkah 2, rusakkan: di `main.go` hapus (atau beri komentar) semua baris
`p.mu.Lock()` dan `defer p.mu.Unlock()`. Simpan, jalankan ulang
`make serve-race p=a5-crud` dan `sh a5-crud/beban.sh`.
Sekarang terminal server dipenuhi `WARNING: DATA RACE` yang menunjuk baris
mana yang berebut. Kembalikan baris yang dihapus setelah selesai.

## Konsep
| Konsep | Penjelasan |
|---|---|
| goroutine per request | `net/http` memanggil handler di goroutine baru untuk tiap request |
| data race | dua goroutine memakai data yang sama, minimal satu menulis, tanpa pengaman |
| `sync.Mutex` | kunci: `Lock()` menunggu sampai bebas, `Unlock()` melepas |
| `defer p.mu.Unlock()` | melepas kunci di semua jalur keluar, termasuk `return` awal |
| kembalikan salinan | `slices.Clone` agar pemanggil tidak membaca slice asli di luar kunci |
| `-race` | race detector: melaporkan data race saat program berjalan |
| 204 No Content | sukses tanpa body (umum untuk DELETE) |

## Bandingkan
| | Node.js/NestJS | Go |
|---|---|---|
| Eksekusi request | satu thread, bergantian | banyak goroutine, bersamaan |
| Array bersama | aman tanpa kunci | wajib dijaga |
| Database | database yang mengurus kunci | kalau data di memori, kita yang jaga |

## Rusakkan (eksperimen)
1. Hapus semua `Lock`/`Unlock` seperti di atas dan lihat laporan `DATA RACE`.
2. Di `Daftar()`, ganti `return slices.Clone(p.todos)` jadi `return p.todos`. Jalankan beban sambil menembak `GET /todos` berulang di terminal lain. Apakah race detector protes? Kenapa?
3. Hapus `defer` di `Cari`, ganti dengan `p.mu.Unlock()` hanya sebelum `return Todo{}, false` (lupa Unlock di jalur `return t, true`). Apa yang terjadi pada request kedua? (server membeku: deadlock)
4. Di `Ubah`, ganti loop jadi `for _, t := range p.todos { t.Judul = ... }`. Apakah data berubah? Kenapa tidak?
5. Tambahkan `w.Write([]byte("x"))` setelah `WriteHeader(http.StatusNoContent)`. Apa yang terjadi?

## Tugas kecil
Tambah `PATCH /todos/{id}/selesai` yang hanya membalik nilai `selesai`
(true jadi false dan sebaliknya) tanpa body. Taruh logikanya sebagai method baru
`Balik(id int) (Todo, bool)` di `Penyimpanan`, lengkap dengan kunci.

## Cek paham
1. Kenapa array biasa aman di Node.js tapi tidak di Go?
2. Apa yang dijaga `Mutex`, dan kenapa `Daftar()` mengembalikan salinan?
3. Kenapa memakai `defer p.mu.Unlock()` dan bukan `Unlock()` di akhir function?
4. Apa arti `204`, dan kenapa tidak boleh menulis body sesudahnya?
