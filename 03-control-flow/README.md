# 03 - Control Flow

Tujuan: menguasai `if`, `for`, dan `switch` gaya Go.

## Jalankan

```bash
make run p=03-control-flow
```

## Yang dipelajari

- **`if` tanpa kurung**, kurung kurawal wajib, dan `{` harus satu baris dengan `if`.
- **`if` dengan statement awal:** `if x := hitung(); x > 0 { ... }`. Variabel `x` hanya hidup di blok if-else itu. Pola ini akan sering muncul di penanganan error.
- **Hanya ada `for`.** Satu kata kunci untuk empat gaya:
  - klasik: `for i := 0; i < n; i++`
  - seperti while: `for kondisi { }`
  - tanpa akhir: `for { }` + `break`
  - `for range`: untuk string, slice, map, dan angka (`for i := range 3`)
- **`switch` tanpa `break`:** otomatis berhenti setelah satu case cocok. Pakai `fallthrough` kalau memang mau lanjut.
- **`switch` tanpa ekspresi** menggantikan rantai `if / else if`.
- **Label** (`break luar`) untuk keluar dari perulangan bersarang.

## Dibanding yang sudah kamu tahu

| Hal | Go | JS / PHP |
|---|---|---|
| while | `for kondisi { }` | `while (kondisi) { }` |
| kondisi | tanpa kurung | pakai kurung |
| kondisi harus boolean | ya, `if 1 {}` error | `if (1)` valid |
| switch | otomatis break | perlu `break` |
| ternary `a ? b : c` | tidak ada | ada |
| `foreach` | `for _, v := range xs` | `foreach` / `for...of` |

Tidak ada operator ternary di Go. Pakai `if` biasa.

## Coba ubah

1. Tulis `if nilai {` (angka sebagai kondisi). Baca errornya.
2. Pindahkan `{` ke baris baru setelah `if nilai >= 90`. Baca errornya.
3. Hapus label `luar` dan ubah `break luar` jadi `break`. Apa output-nya berubah?
4. Hapus `fallthrough`. Case mana yang jalan?
5. Ubah `hari := 3` jadi `hari := 9`. Case mana yang kena?
6. Di loop `continue`, ganti kondisi supaya yang tercetak hanya kelipatan 3.

## Tantangan

Buat `03-control-flow/prima/main.go` yang menerima flag `-n` (int) lalu mencetak semua bilangan prima dari 2 sampai `n`, dipisah spasi. Contoh `-n=30` mencetak `2 3 5 7 11 13 17 19 23 29`.

Petunjuk: loop luar untuk tiap angka, loop dalam untuk cek pembagi dari 2 sampai angka-1, dan `continue` / label untuk melompat ke angka berikutnya. Pakai `flag.Int` seperti materi 01.

```bash
make run p=03-control-flow/prima a="-n=30"
```

## Pertanyaan untuk dicek pemahaman

1. Apa pengganti `while` di Go?
2. Kenapa `switch` di Go tidak butuh `break`? Kapan `fallthrough` dipakai?
3. Apa gunanya `if x := f(); x > 0 {` dibanding mendeklarasikan `x` sebelum `if`?
4. Bagaimana keluar dari dua loop bersarang sekaligus?
5. Kenapa `for i := range 3` mencetak 0, 1, 2 dan bukan 1, 2, 3?
