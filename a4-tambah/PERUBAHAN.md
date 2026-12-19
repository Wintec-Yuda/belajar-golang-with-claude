# Perubahan dari A3 ke A4

| Yang berubah | A3 | A4 |
|---|---|---|
| Route | GET saja | + `POST /todos` |
| Data masuk | tidak ada | JSON di body, dibaca `json.NewDecoder(r.Body).Decode(&input)` |
| Tipe baru | `Todo` | + `TambahTodoInput` (hanya `judul`) |
| Validasi | id angka | + judul tidak boleh kosong (`strings.TrimSpace`) |
| Status baru | 200, 400, 404 | + **201 Created** + header `Location` |
| Data berubah | tetap | `todos` bertambah lewat `append`, `idBerikut` naik |

Cari komentar `// BARU:` di `main.go`.
