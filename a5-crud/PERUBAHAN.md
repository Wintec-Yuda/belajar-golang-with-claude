# Perubahan dari A4 ke A5

| Yang berubah | A4 | A5 |
|---|---|---|
| Route | GET, POST | + `PUT /todos/{id}`, `DELETE /todos/{id}` |
| Data | variabel global `todos`, `idBerikut` | dibungkus struct `Penyimpanan` + `sync.Mutex` |
| Akses data | langsung di handler | lewat method: `Daftar`, `Cari`, `Tambah`, `Ubah`, `Hapus` |
| Keamanan bersamaan | tidak aman | tiap method `Lock` + `defer Unlock` |
| Status baru | 200, 201, 400, 404 | + **204 No Content** (DELETE) |
| Kode berulang | disalin tiap handler | helper `ambilID` dan `bacaInput` |

File baru: `beban.sh` (menembak server dengan 20 request sekaligus).
Makefile: target baru `make serve-race`.

Cari komentar `// BARU:` di `main.go`.
