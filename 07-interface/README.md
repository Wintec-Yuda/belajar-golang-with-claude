# 07 - Interface

Tujuan: memahami interface Go yang dipenuhi secara implisit, dan memakainya untuk polimorfisme dan desain yang mudah diuji.

## Jalankan

```bash
make run p=07-interface
```

## Yang dipelajari

- **Interface = daftar method.** Tipe memenuhinya otomatis, tanpa `implements`.
- **Polimorfisme:** function menerima interface, bisa dipanggil dengan tipe apa pun yang cocok.
- **`any`** = interface kosong, bisa menampung nilai apa saja.
- **Type assertion** `v, ok := x.(Tipe)` dan **type switch** `switch x := v.(type)`.
- **`error` itu interface** dengan satu method `Error() string`. Tipe error buatan sendiri tinggal punya method itu.
- **Interface untuk dependency injection:** `Layanan` bergantung pada `Pengirim` (interface), jadi implementasi asli dan palsu bisa ditukar.
- **Method set:** method dengan pointer receiver hanya dimiliki `*T`, jadi `T` biasa tidak memenuhi interface itu.
- **Interface standard library:** `io.Writer`, `fmt.Stringer`, `error`.
- **Jebakan:** interface berisi pointer `nil` tidak sama dengan `nil`.

## Filosofi Go

- **Interface kecil itu bagus.** Satu atau dua method sudah cukup, contohnya `io.Writer` yang hanya punya `Write`.
- **Interface didefinisikan di pihak yang memakai**, bukan di pihak yang menyediakan.
- **"Terima interface, kembalikan struct."** Parameter berupa interface membuat function fleksibel, return berupa struct konkret membuat pemanggil punya semua method-nya.

## Dibanding yang sudah kamu tahu

| NestJS / Laravel | Go |
|---|---|
| `class A implements Bentuk` | cukup punya method yang sama |
| `interface` TypeScript (hanya saat compile) | interface Go ada saat jalan (menyimpan tipe + nilai) |
| inject service lewat constructor + DI container | inject lewat parameter constructor, tanpa container |
| mock service di unit test | buat struct palsu yang memenuhi interface |
| `instanceof` | type assertion / type switch |

## Coba ubah

1. Hapus method `Keliling` dari `Lingkaran`. Baca pesan error compile-nya.
2. Tambah tipe `Segitiga` dengan `Luas` dan `Keliling`, lalu masukkan ke `daftar` tanpa mengubah `cetakInfo`. Inilah inti polimorfisme.
3. Aktifkan baris `var q Penambah = Counter{}` dan baca errornya.
4. Di bagian 3, tambah `case float64` supaya `3.14` tidak jatuh ke `default`.
5. Ubah `b.(Lingkaran)` jadi `b.(Persegi)` tanpa `ok` (`p := b.(Persegi)`). Apa yang terjadi saat dijalankan?

## Tantangan

Buat `07-interface/notifikasi/main.go`:

1. Interface `Notifier` dengan method `Kirim(pesan string) error`.
2. Tiga implementasi: `Konsol` (mencetak), `Berkas` (menulis ke `strings.Builder` sebagai pengganti file), dan `Gagal` (selalu mengembalikan error).
3. Function `sebarkan(pesan string, daftar []Notifier) []error` yang mengirim ke semua dan mengumpulkan error yang muncul.
4. Di `main`, kirim satu pesan ke ketiganya dan cetak error yang terkumpul.

```bash
make run p=07-interface/notifikasi
```

## Pertanyaan untuk dicek pemahaman

1. Kenapa Go tidak butuh kata `implements`? Apa untung ruginya?
2. Kenapa `Counter{}` tidak memenuhi `Penambah`, tapi `&Counter{}` memenuhi?
3. Kenapa `bentuk == nil` bernilai `false` padahal pointer di dalamnya `nil`?
4. Bagaimana interface membantu membuat unit test tanpa mengirim email sungguhan?
5. Kapan memakai `any`, dan kenapa sebaiknya dihindari kalau bisa?
