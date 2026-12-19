# A2 - Daftar todo dalam JSON

## Skenario
Server A1 hanya menjawab teks. API sungguhan menjawab **JSON**. Di langkah ini
kita punya tiga todo di memori dan menampilkannya lewat `GET /todos`.

## Menjalankan
```bash
make dev p=a2-daftar
```
Terminal lain:
```bash
curl -i http://localhost:8080/todos
```
(Hentikan server A1 dulu dengan Ctrl+C, karena port 8080 sama.)

## Tebak dulu
1. Nama field di JSON: `id` atau `ID`? Kenapa?
2. Kalau tag `json:"judul"` dihapus dari field `Judul`, nama field di JSON jadi apa?
3. Kalau `Judul` diganti jadi `judul` (huruf kecil), apa yang terjadi di JSON?
4. Kalau baris `w.Header().Set("Content-Type", ...)` dihapus, apa header `Content-Type` yang dikirim Go? (lihat `curl -i`)

## Konsep
| Konsep | Penjelasan |
|---|---|
| struct tag | `` `json:"judul"` `` menentukan nama field di JSON |
| exported | huruf besar = ikut di-encode, huruf kecil = diabaikan diam-diam |
| `json.NewEncoder(w).Encode(x)` | ubah nilai Go jadi JSON, tulis ke `w` |
| `w.Header().Set` | harus sebelum tulisan pertama ke body |

## Bandingkan
| | NestJS/Express | Laravel | Go |
|---|---|---|---|
| Kirim JSON | `res.json(x)` | `response()->json($x)` | set header + `Encode` |
| Nama field | properti object | atribut model | struct tag |

## Rusakkan (eksperimen)
1. Hapus semua tag `json:"..."`, `curl` lagi. Nama field berubah jadi apa?
2. Ubah `Selesai` jadi `selesai` (huruf kecil). Field itu muncul atau hilang?
3. Pindahkan baris `Header().Set` ke SETELAH `Encode`. Apa `Content-Type` yang terkirim?
4. Kosongkan slice: `var todos = []Todo{}` lalu ganti jadi `var todos []Todo` (nil). Bandingkan: `[]` atau `null`?
5. Tambah tag `json:"-"` pada `ID`. Apa yang terjadi?

## Tugas kecil
Tambah `GET /todos/ringkasan` yang mengembalikan JSON seperti
`{"total": 3, "selesai": 1}`. Petunjuk: hitung dengan `for ... range`, lalu
encode `map[string]int` atau struct baru.

## Cek paham
1. Kenapa field yang diawali huruf kecil tidak muncul di JSON?
2. Apa gunanya struct tag, dan kapan nama JSON perlu beda dari nama field Go?
3. Kenapa header harus dipasang sebelum `Encode`?
4. Apa beda `[]` dan `null` di JSON, dan dari mana bedanya di kode Go?
