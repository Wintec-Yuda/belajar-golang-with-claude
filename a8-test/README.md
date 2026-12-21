# A8 - Testing

## Skenario
Kode sudah banyak lapisan dan middleware. Setiap kali mengubah sesuatu, kamu
harus menjalankan server dan `curl` satu-satu untuk memastikan tidak ada yang
rusak. Itu lambat dan gampang terlewat. Test otomatis menjalankan semuanya dalam
sekitar satu detik.

Pemisahan lapisan di A6 terbayar di sini: `Service` bisa diuji tanpa HTTP dan
tanpa database, cukup dengan Store palsu.

## Menjalankan
```bash
make test p=a8-test
make test p=a8-test a="-race -cover"
```
`-race` memasang race detector, `-cover` menampilkan persentase kode yang tersentuh test.
Menjalankan satu test saja: `make test p=a8-test a="-run TestServiceTambah"`.

## Konsep
| Konsep | Penjelasan |
|---|---|
| `xxx_test.go` + `TestXxx(t *testing.T)` | aturan nama; `go test` menemukannya otomatis |
| `t.Errorf` vs `t.Fatalf` | lanjut vs berhenti saat gagal |
| table-driven test | kasus dalam slice, dijalankan dengan `t.Run`; tambah kasus = tambah satu baris |
| `fakeStore` | implementasi palsu dari interface `Store`, disuntikkan ke `Service` |
| `httptest.NewRequest` / `NewRecorder` | uji handler tanpa menyalakan server dan tanpa port |
| test regresi | test yang dibuat dari bug nyata supaya bug itu tidak kembali |
| `sync.WaitGroup` | menunggu banyak goroutine selesai (`Add`, `Done`, `Wait`) |
| `-race` | test concurrent hanya bermakna kalau dijalankan dengan ini |
| `-cover` | seberapa banyak kode yang dilewati test (bukan jaminan kualitas) |

## Bandingkan
| | Jest/NestJS | PHPUnit/Laravel | Go |
|---|---|---|---|
| Framework | Jest | PHPUnit/Pest | bawaan (`testing`), tanpa install |
| Assertion | `expect(x).toBe(y)` | `$this->assertEquals` | `if got != want { t.Errorf }` |
| Mock | `jest.fn()`, `@nestjs/testing` | Mockery | tulis struct palsu sendiri (interface kecil) |
| Test HTTP | supertest | `$this->get('/x')` | `httptest` |
| Jalankan | `npm test` | `php artisan test` | `go test ./...` |

## Rusakkan (eksperimen)
Tujuannya melihat test **gagal** saat kode salah. Test yang tidak pernah gagal belum terbukti berguna.
1. Di `todo/service.go` ubah `maksJudul = 100` jadi `10`. Test mana yang gagal, dan apa pesannya?
2. Di `todo/store.go`, hapus `m.mu.Lock()` dan `defer m.mu.Unlock()` di `Tambah`. Jalankan `a="-race"`. Tanpa `-race`, apakah test lolos? (kemungkinan lolos: itulah bahayanya data race)
3. Di `middleware/errormux.go`, ganti `mux.ServeHTTP(w, r)` pada route yang cocok jadi `h.ServeHTTP(w, r)`. Test mana yang menangkap bug A7 itu?
4. Di `service_test.go`, ubah `strings.Repeat("é", 100)` jadi `strings.Repeat("é", 101)` pada kasus "lolos". Apa yang terjadi, dan kenapa kita menghitung rune, bukan byte?
5. Ganti `t.Fatalf` jadi `t.Errorf` di `TestServiceTambah_Validasi` pada pemeriksaan `errors.As`. Lalu rusakkan validasi. Apa bedanya pada hasil test?

## Tugas kecil
Tambah test untuk aturan yang kamu pilih sendiri. Misalnya aturan baru di service:
"todo yang sudah selesai tidak boleh dihapus" (`ErrTerkunci`). Urutan yang
disarankan: tulis test-nya dulu (gagal), baru ubah `Service` sampai lulus.

## Cek paham
1. Kenapa test `Service` memakai `fakeStore`, bukan `MemoryStore`?
2. Kenapa `serverUji()` dipanggil di setiap sub-test, bukan dibuat sekali?
3. Apa gunanya test regresi, dan bug mana di proyek ini yang punya test regresi?
4. Kenapa coverage 100% tidak berarti kode bebas bug?
