# Perubahan dari A5 ke A6

**Perilaku API tidak berubah** (endpoint dan status sama). Yang berubah hanya cara kode disusun, ditambah satu aturan baru (judul maksimal 100 karakter).

| Yang berubah | A5 | A6 |
|---|---|---|
| Struktur file | satu `main.go` | `main.go` + package `todo/` (4 file) |
| Data | `Penyimpanan` (struct konkret) | interface `Store` + `MemoryStore` |
| Validasi | di `bacaInput` (handler) | di `Service` (aturan bisnis) |
| Error | handler langsung menulis 404/400 | service mengembalikan `ErrNotFound`/`*ErrValidasi`, handler menerjemahkan di `kirimErrorService` |
| Merakit | variabel global `db` | `main` membuat `store -> service -> handler` secara manual |
| Import | hanya stdlib | + `belajar-golang/a6-lapisan/todo` (package sendiri) |

## Aliran satu request

```
HTTP request
   |
Handler  (todo/handler.go)  baca path/body, tulis status + JSON
   |  memanggil
Service  (todo/service.go)  validasi, aturan bisnis, error murni
   |  memanggil (lewat interface)
Store    (todo/store.go)    simpan/ambil data
```

Aturan: panah hanya ke bawah. Handler tidak menyentuh Store, Service tidak tahu HTTP.

Cari komentar `// BARU:` di tiap file.
