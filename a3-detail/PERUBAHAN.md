# Perubahan dari A2 ke A3

| Yang berubah | A2 | A3 |
|---|---|---|
| Route | `GET /todos` | + `GET /todos/{id}` |
| Ambil parameter URL | tidak ada | `r.PathValue("id")` (selalu string) |
| Konversi | tidak ada | `strconv.Atoi` (string -> int, bisa error) |
| Status | hanya 200 | 200, 400 (id bukan angka), 404 (tidak ketemu) |
| Kirim response | tulis manual di handler | helper `kirimJSON` dan `kirimError` |
| Format error | teks | JSON `{"error": "..."}` |

Cari komentar `// BARU:` di `main.go`.
