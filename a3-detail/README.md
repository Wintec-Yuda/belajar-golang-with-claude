# A3 - Detail satu todo

## Skenario
Klien ingin satu todo saja: `GET /todos/2`. Kita belajar mengambil bagian dari
URL, mengubahnya jadi angka, dan menjawab dengan benar saat datanya tidak ada.

## Menjalankan
```bash
make dev p=a3-detail
```
```bash
curl -i http://localhost:8080/todos/2
curl -i http://localhost:8080/todos/99
curl -i http://localhost:8080/todos/abc
curl -i http://localhost:8080/todos/
```

## Tebak dulu
1. `/todos/2` -> status dan isinya apa?
2. `/todos/99` -> status apa? Siapa yang menjawab: `ServeMux` atau kode kita?
3. `/todos/abc` -> status apa, dan kenapa bukan 404?
4. `/todos/` (ada garis miring di akhir) -> status apa?

## Konsep
| Konsep | Penjelasan |
|---|---|
| `{id}` di pola | wildcard, cocok dengan satu segmen path |
| `r.PathValue("id")` | nilai wildcard, selalu `string` |
| `strconv.Atoi` | string -> int, mengembalikan `(int, error)` |
| 400 vs 404 | 400 = permintaan salah bentuk, 404 = bentuk benar tapi datanya tidak ada |
| helper function | satu tempat untuk urutan header -> status -> body |

## Bandingkan
| | NestJS | Laravel | Go |
|---|---|---|---|
| Parameter URL | `@Param('id')` | `{id}` di route | `r.PathValue("id")` |
| Ubah ke angka | `ParseIntPipe` otomatis | otomatis/cast | `strconv.Atoi` manual |
| Tidak ketemu | `NotFoundException` | `findOrFail` -> 404 | tulis sendiri |

## Rusakkan (eksperimen)
1. Hapus `return` setelah `kirimError(... 400 ...)`. Apa yang terjadi di `/todos/abc`?
2. Di `kirimJSON`, tukar urutan: `WriteHeader` dulu baru `Header().Set`. Apa `Content-Type`-nya?
3. Ganti `strconv.Atoi` dengan mengabaikan error: `id, _ := strconv.Atoi(idStr)`. Apa hasil `/todos/abc`? (petunjuk: zero value `int`)
4. Coba `/todos/-1` dan `/todos/1.5`. Apa hasilnya, dan kenapa?
5. Ubah pola jadi `"GET /todos/{id}/"` (ada garis miring akhir). Apa yang berubah untuk `/todos/2`?

## Tugas kecil
Tambah `GET /todos/{id}/judul` yang hanya mengembalikan `{"judul": "..."}`.
Gunakan ulang logika pencarian: pikirkan memindahkannya ke function
`cariTodo(id int) (Todo, bool)` supaya tidak menulis loop dua kali.

## Cek paham
1. Kenapa `PathValue` mengembalikan string dan kita yang harus mengubahnya?
2. Apa beda 400 dan 404 pada kasus ini?
3. Kenapa urutan di `kirimJSON` harus header -> status -> body?
4. Apa untungnya function `cariTodo(id) (Todo, bool)` dibanding loop di handler?
