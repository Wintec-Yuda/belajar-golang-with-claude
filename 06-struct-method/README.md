# 06 - Struct dan Method

Tujuan: memodelkan data dan perilaku tanpa class.

## Jalankan

```bash
make run p=06-struct-method
```

## Yang dipelajari

- **Struct:** `type Produk struct { ... }`, field diakses dengan titik.
- **Cara membuat:** pakai nama field (`Produk{Nama: "Kopi"}`), jangan bergantung pada urutan.
- **Zero value:** semua field otomatis terisi zero value.
- **Constructor:** function `NewXxx` yang mengembalikan `(*Xxx, error)`, tempat validasi.
- **Method:** `func (p Produk) Label() string`.
- **Value vs pointer receiver:**
  - `(p Produk)` bekerja pada salinan, untuk method yang hanya membaca.
  - `(p *Produk)` bekerja pada aslinya, wajib kalau mengubah isi.
- **Embedding:** pengganti pewarisan, field dan method "naik" ke tipe luar.
- **Struct tag** (`` `json:"id"` ``): metadata untuk package lain, dipakai di materi 13.
- **Huruf besar pada field** = bisa diakses dan di-encode ke JSON.

## Dibanding yang sudah kamu tahu

| NestJS / Laravel | Go |
|---|---|
| `class Produk { }` | `type Produk struct { }` |
| `new Produk(...)` / `constructor` | function `NewProduk(...)` |
| method di dalam class | method di luar struct, dengan receiver |
| `extends` | embedding (composition) |
| `this.stok -= n` | `p.Stok -= n` (receiver pointer) |
| DTO / Entity / Model | struct + tag |
| `private` / `public` | huruf kecil / huruf besar |

## Coba ubah

1. Ubah `Kurangi` jadi value receiver `(p Produk)`. Apa yang terjadi pada stok?
2. Di bagian 6, aktifkan baris `gudang["kopi"].Stok = 99`. Baca errornya.
3. Ubah `Nama` jadi `nama` (huruf kecil) di `Produk`. Apakah `go vet` atau compiler protes? Apa yang berubah untuk package lain?
4. Di bagian 5, ganti `[]Produk` jadi `[]*Produk`. Apakah `p.Stok = 0` di dalam `range` sekarang mengubah aslinya?
5. Tambahkan field `Nama` ke `Timestamps`. Apa yang dicetak `u.Nama`, dan bagaimana mengakses yang milik `Timestamps`?

## Tantangan

Buat `06-struct-method/rekening/main.go`:

1. Struct `Rekening` dengan field `Pemilik string` dan `saldo float64` (huruf kecil, sengaja private).
2. `NewRekening(pemilik string, saldoAwal float64) (*Rekening, error)`: error kalau pemilik kosong atau saldo negatif.
3. Method `Setor(jumlah float64) error`, `Tarik(jumlah float64) error` (error kalau saldo kurang), dan `Saldo() float64`.
4. Di `main`, buat rekening, lakukan beberapa transaksi, lalu cetak error yang muncul.

```bash
make run p=06-struct-method/rekening
```

## Pertanyaan untuk dicek pemahaman

1. Kapan memakai pointer receiver dan kapan value receiver?
2. Kenapa `for _, p := range daftar { p.Stok = 0 }` tidak mengubah apa-apa?
3. Kenapa struct di dalam map tidak bisa diubah langsung?
4. Apa beda embedding dengan `extends`?
5. Kenapa constructor di Go cuma function biasa bernama `NewXxx`?
