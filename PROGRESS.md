# Progress Belajar Golang

Latar belakang: sudah bisa backend (NestJS, Node, Laravel). Fokus: backend/API di Go.
Metode: 1 folder = 1 materi, jalankan dulu, baca kode, tanya, kerjakan tantangan, baru lanjut.

## Daftar materi

| # | Materi | Status | Tanggal selesai |
|---|--------|--------|-----------------|
| 01 | hello: package, import, func main, modul, flag | selesai | 2026-12-16 |
| 02 | variabel, tipe data, konstanta, zero value | selesai | 2026-12-16 |
| 03 | control flow: if, for, switch | selesai | 2026-12-17 |
| 04 | function: multiple return, error sebagai nilai | selesai | 2026-12-17 |
| 05 | slice dan map | selesai | 2026-12-19 |
| 06 | struct dan method | selesai | 2026-12-19 |
| 07 | interface | selesai | 2026-12-19 |
| 08 | error handling: wrap, custom error | selesai | 2026-12-19 |
| 09 | pointer | selesai | 2026-12-19 |
| 10 | goroutine dan channel | sedang | |
| 11 | testing | belum | |
| 12 | HTTP server (net/http) | belum | |
| 13 | JSON dan file | belum | |
| 14 | database (Postgres) | belum | |
| 15 | project akhir: REST API | belum | |

## Yang sudah paham

- **01 hello:** struktur program (`package main`, `func main`), import, function dengan tipe setelah nama, `:=` vs `var`, huruf besar = exported. `flag.String` mengembalikan pointer (`*string`) yang diisi saat `flag.Parse()`, nilainya diambil dengan `*nama`.
- **02 variabel & tipe:** zero value (`0`, `""`, `false`, `nil`), tiga cara deklarasi, variabel tak terpakai = error, konversi tipe harus eksplisit, `7/2` = 3 (integer), overflow wrap diam-diam, `len` string = byte (rune = karakter), `iota` untuk enum/satuan, shadowing dengan `:=` di blok baru.
- **03 control flow:** `if` tanpa kurung (kondisi harus boolean), `if` dengan statement awal, hanya ada `for` (klasik, while, tanpa akhir, range), `switch` otomatis berhenti (`fallthrough` untuk lanjut), switch tanpa ekspresi, label untuk `break` loop bersarang, tidak ada ternary.
- **04 function & error:** multiple return, named return, `error` sebagai return terakhir (hanya untuk function yang bisa gagal), `errors.New` / `fmt.Errorf` + `%w` / `errors.Is`, variadic, function sebagai nilai, closure, `defer` (LIFO).
- **05 slice & map:** array disalin penuh, slice = jendela ke array (`len`/`cap`), `s = append(s, x)` wajib ditampung, `s[a:b]` berbagi memori (pakai `slices.Clone` untuk salinan), package `slices`, map dengan comma ok, urutan iterasi map acak, nil map panic saat ditulis.
- **06 struct & method:** struct dan zero value, `NewXxx` sebagai constructor (`(*T, error)`), value receiver (salinan, baca saja) vs pointer receiver (mengubah aslinya), `range` menyalin struct, elemen map tidak bisa diubah langsung, `String()` dipanggil otomatis oleh `fmt`, embedding sebagai pengganti `extends`, struct tag untuk JSON.
- **07 interface:** dipenuhi implisit (tanpa `implements`), polimorfisme lewat `[]Interface`, type assertion `v, ok := x.(T)` dan type switch, `error` adalah interface (`Error() string`), interface untuk menukar implementasi (asli vs palsu untuk testing), pointer receiver hanya dimiliki `*T`, interface kecil seperti `io.Writer`, interface berisi nil pointer != `nil`.
- **08 error handling:** sentinel error, tipe error khusus, tipe pembungkus dengan `Unwrap`, `fmt.Errorf("...: %w")` menjaga rantai (`%v` memutusnya), `errors.Is` / `errors.As` / `errors.Join`, tambah konteks di tiap lapisan dan terjemahkan error di satu tempat, jangan log lalu return, `panic`/`recover` hanya untuk kondisi tak terpulihkan, jebakan typed nil (kembalikan `nil` literal).
- **09 pointer:** `&x` / `*p` / `*T`, semua nilai disalin saat dioper, pointer menyalin alamat saja, auto-deref untuk struct, `&T{}` dan `new`, nil pointer deref = panic, `*T` sebagai nilai opsional (beda dari zero value), slice/map berisi pointer tapi `append`/reassign di dalam function tidak terlihat, `[]T` vs `[]*T` pada `range`, variabel loop per-iterasi sejak Go 1.22, pakai pointer hanya bila perlu mengubah/struct besar/opsional.

## Yang masih ragu / perlu diulang

(diisi saat ada konsep yang belum nempel)

## Catatan tanya-jawab penting

- **Kenapa `flag.String` pakai `*nama`?** Ia mengembalikan alamat ("kotak") berisi nilai default. `flag.Parse()` mengisi kotak itu dari argumen, `*nama` membuka isinya. Kalau mengembalikan string biasa, kita hanya dapat salinan yang tidak ikut berubah.
- **`&x` dan `*p`:** `&x` = alamat x, `*p` = isi yang ditunjuk p. Di Go semua nilai disalin saat dioper, jadi pointer dipakai agar function bisa mengubah aslinya. Pointer `nil` yang di-deref = panic. Dibahas penuh di materi 09.
- **Named return:** `return` kosong mengembalikan variabel yang namanya ada di signature; isi dengan `=`, bukan `:=`.
- **Pola error:** gagal = `return zeroValue, err`, sukses = `return hasil, nil`.
- **`defer`:** jalan saat function akan selesai, termasuk lewat `return` lebih awal. Tidak jalan kalau `os.Exit()`.
