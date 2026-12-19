# Perubahan dari A1 ke A2

| Yang berubah | A1 | A2 |
|---|---|---|
| Isi response | teks biasa (`pong`) | JSON (daftar todo) |
| Data | tidak ada | slice `todos` di memori |
| Tipe baru | tidak ada | `struct Todo` dengan tag `json:"..."` |
| Package baru | `fmt` | `encoding/json` |
| Header | tidak diatur | `Content-Type: application/json` |

Yang tetap sama: `ServeMux`, pola `"GET /todos"`, `ListenAndServe`.
Cari komentar `// BARU:` di `main.go`.
