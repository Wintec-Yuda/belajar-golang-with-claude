# 04 - Function dan Error sebagai Nilai

Tujuan: menulis function gaya Go dan memahami cara Go menangani kegagalan.

## Jalankan

```bash
make run p=04-function
```

## Yang dipelajari

- **Multiple return:** `hasil, sisa := bagiSisa(17, 5)`.
- **Named return:** nama hasil di signature. Pakai seperlunya, di function pendek saja.
- **Error adalah nilai:** return terakhir bertipe `error`, `nil` berarti sukses.
- **Pola wajib:** `if err != nil { ... }`.
- **Membuat error:** `errors.New("...")` dan `fmt.Errorf("konteks: %w", err)`.
- **Mengenali error:** `errors.Is(err, ErrBagiNol)`.
- **Variadic** `...int`, **function sebagai nilai**, **closure**, dan **`defer`**.

## Dibanding yang sudah kamu tahu

| NestJS / Laravel | Go |
|---|---|
| `throw new Error()` | `return 0, errors.New(...)` |
| `try { } catch (e) { }` | `if err != nil { }` |
| error bisa lewat beberapa lapisan tanpa ditulis | tiap lapisan harus mengembalikan sendiri |
| `finally` | `defer` |
| `return { hasil, sisa }` | `return hasil, sisa` |

Go punya `panic`, tapi itu untuk bug yang tidak bisa dipulihkan, bukan untuk alur normal seperti input salah.

## Coba ubah

1. Tulis `h := bagi(10, 2)` (hanya satu variabel). Baca errornya.
2. Terima `err` dari `parseUmur` tapi jangan dipakai. Apa yang terjadi? Lalu ganti dengan `_`. Kenapa ini berbahaya?
3. Di `parseUmur`, ganti `%w` jadi `%v`. Output berubah atau tidak?
4. Pindahkan `b := penghitung()` menjadi `b := a`. Apa hasil `b()`?
5. Di `contohDefer`, tambah `defer` ketiga. Tebak urutannya dulu, baru jalankan.

## Tantangan

Buat `04-function/kalkulator/main.go` dengan flag `-a` dan `-b` (float64) serta `-op` (string: `+ - x /`). Buat function `hitung(a, b float64, op string) (float64, error)`:

- operator tidak dikenal mengembalikan error,
- bagi nol mengembalikan error,
- kalau error, cetak ke `os.Stderr` dan `os.Exit(1)`.

```bash
make run p=04-function/kalkulator a="-a=10 -b=4 -op=/"
```

Pakai `x` untuk kali, karena `*` dibaca shell sebagai wildcard.

## Pertanyaan untuk dicek pemahaman

1. Kenapa error ditaruh di return terakhir, dan apa artinya `nil`?
2. Apa beda `errors.New` dan `fmt.Errorf`?
3. Kapan `defer` dijalankan, dan dalam urutan apa?
4. Kenapa `a()` mencetak 1, 2, 3 tapi `b()` mulai lagi dari 1?
