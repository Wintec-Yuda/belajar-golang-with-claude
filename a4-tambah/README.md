# A4 - Tambah todo (POST)

## Skenario
Sampai A3 data hanya bisa dibaca. Sekarang klien mengirim JSON
`{"judul": "..."}` dan server menambahkannya.

## Menjalankan
```bash
make dev p=a4-tambah
```
```bash
curl -i -X POST http://localhost:8080/todos -d '{"judul":"Belajar POST"}'
curl -i http://localhost:8080/todos
curl -i -X POST http://localhost:8080/todos -d '{"judul":"   "}'
curl -i -X POST http://localhost:8080/todos -d 'bukan json'
curl -i -X POST http://localhost:8080/todos -d '{"judul":"x","id":99,"selesai":true}'
```

## Tebak dulu
1. POST pertama: status apa, dan `id` berapa? Apa isi header `Location`?
2. Setelah itu `GET /todos`: ada berapa todo?
3. `{"judul":"   "}` (hanya spasi): status apa?
4. `bukan json`: status apa, dan siapa yang mendeteksi masalahnya?
5. Terakhir: klien mengirim `"id":99,"selesai":true`. Berapa id dan selesai todo barunya?
6. Matikan server (Ctrl+C), nyalakan lagi, `GET /todos`. Todo hasil POST masih ada?

## Konsep
| Konsep | Penjelasan |
|---|---|
| `r.Body` | isi request, bisa dibaca sekali (stream) |
| `Decode(&input)` | JSON -> struct, perlu pointer agar variabel bisa diisi |
| struct input terpisah | klien tidak boleh menentukan `id` atau `selesai` |
| 201 Created | status untuk sumber baru, bukan 200 |
| `Location` | header yang menunjuk URL sumber baru |
| validasi | tidak ada bawaan, kita tulis `if` sendiri |

## Bandingkan
| | NestJS | Laravel | Go |
|---|---|---|---|
| Baca body | `@Body() dto` | `$request->input()` | `Decode(&input)` |
| Validasi | `class-validator` | `$request->validate()` | `if` manual |
| Status | 201 otomatis di `@Post` | 201 manual/`response()->json(..., 201)` | `WriteHeader(201)` manual |

## Rusakkan (eksperimen)
1. Hapus `&` di `Decode(&input)` jadi `Decode(input)`. Apa yang terjadi? (petunjuk: materi pointer, dan `go vet`)
2. Hapus baris `strings.TrimSpace`. Apakah `{"judul":"   "}` masih ditolak?
3. Ganti `idBerikut++` dengan menghitung `len(todos)+1`. Skenario apa yang membuat id bentrok? (petunjuk: nanti ada DELETE)
4. Ganti `Decode` dengan `dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields(); dec.Decode(&input)`. Apa yang terjadi saat klien mengirim field `id`?
5. Hapus `Location`. Klien masih dapat todo barunya, jadi apa kerugiannya?

## Tugas kecil
Tolak judul yang lebih dari 100 karakter dengan 400 dan pesan yang jelas.
Hati-hati: `len(string)` menghitung **byte**, bukan karakter (materi 02). Untuk
karakter, pakai `utf8.RuneCountInString` atau `len([]rune(judul))`.

## Cek paham
1. Kenapa kita memakai `TambahTodoInput`, bukan langsung `Todo`, untuk data masuk?
2. Kenapa `Decode` butuh `&input`?
3. Apa beda 200 dan 201, dan untuk apa `Location`?
4. Apa yang terjadi kalau dua klien POST bersamaan, dan kenapa itu berbahaya? (jawabannya jadi bahan A5)
