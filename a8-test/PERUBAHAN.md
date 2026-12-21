# Perubahan dari A7 ke A8

**Kode aplikasi tidak berubah sama sekali** (salinan A7). Yang baru hanya file `_test.go`.

| File baru | Menguji | Alat |
|---|---|---|
| `todo/service_test.go` | aturan bisnis (validasi, `ErrNotFound`) | `fakeStore` (Store palsu), table-driven |
| `todo/handler_test.go` | status, header, JSON, alur lengkap | `httptest.NewRequest`, `httptest.NewRecorder` |
| `todo/store_test.go` | aman dari akses bersamaan, salinan | `sync.WaitGroup` + `-race` |
| `middleware/middleware_test.go` | Recover, RequestID, 404/405, urutan rantai | `httptest`, test regresi |

Makefile: `make test` sekarang menerima opsi lewat `a=`, misalnya `a="-race -cover"`.

## Aturan dasar `go test`
- File bernama `xxx_test.go`, di folder yang sama dengan kode yang diuji.
- Function bernama `TestXxx(t *testing.T)`.
- `t.Errorf` = catat gagal tapi lanjut; `t.Fatalf` = catat gagal dan berhenti.
- Tidak ada framework: `if got != want { t.Errorf(...) }`.
