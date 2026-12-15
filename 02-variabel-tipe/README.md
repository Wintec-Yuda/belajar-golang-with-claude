# 02 - Variabel, Tipe Data, Konstanta

Tujuan: paham cara Go menyimpan data, kenapa tipenya ketat, dan apa itu zero value.

## Jalankan

```bash
make run p=02-variabel-tipe
```

## Yang dipelajari

- **Zero value:** variabel tanpa nilai awal otomatis `0`, `""`, `false`, atau `nil`. Tidak ada `undefined`.
- **Tiga cara deklarasi:** `var x int = 1`, `var x = 1`, `x := 1` (`:=` hanya di dalam function).
- **Variabel tak terpakai = compile error.** Buang dengan `_`.
- **Tipe numerik:** `int`, `int64`, `uint8`, `float64`, dan lainnya. Overflow tidak error, nilainya wrap.
- **Konversi harus eksplisit:** `float64(harga)`. Tidak ada konversi otomatis seperti di JS/PHP.
- **String adalah deretan byte (UTF-8):** `len` menghitung byte, bukan karakter. `rune` = satu karakter Unicode.
- **Konstanta dan `iota`:** untuk enum dan satuan ukuran.
- **Shadowing:** `:=` di blok baru membuat variabel baru dengan nama sama.

## Dibanding yang sudah kamu tahu

| Go | JS/TS | PHP |
|---|---|---|
| `var s string` otomatis `""` | `let s` jadi `undefined` | `$s` belum ada / `null` |
| `7 / 2` = `3` | `7 / 2` = `3.5` | `7 / 2` = `3.5` |
| `"5" + 1` compile error | `"51"` | `6` |
| tidak ada `null` untuk string/int | ada `null`/`undefined` | ada `null` |

## Coba ubah

1. Tulis `var u uint8 = 256`. Baca pesan errornya. Kenapa ini error tapi `kecil++` tidak?
2. Hapus baris `_ = tinggi`. Apa yang terjadi?
3. Ganti `float64(harga) * (1 - diskon)` jadi `harga * (1 - diskon)`. Baca errornya.
4. Ubah `teks` jadi kata Indonesia biasa tanpa emoji. Apakah `len` dan jumlah rune jadi sama?
5. Di bagian shadowing, ubah `n := 10` jadi `n = 10`. Hasil di luar if berubah jadi apa?

## Tantangan

Buat program baru di folder `02-variabel-tipe/suhu/main.go` yang menerima flag `-c` (float64, suhu Celsius), lalu mencetak Fahrenheit dan Kelvin dengan 1 angka desimal. Rumus: `F = C * 9/5 + 32`, `K = C + 273.15`.

Petunjuk: pakai `flag.Float64`, dan hati-hati dengan `9/5` pada integer (lihat bagian 4).

Jalankan dengan:

```bash
make run p=02-variabel-tipe/suhu a="-c=36.6"
```

## Pertanyaan untuk dicek pemahaman

1. Apa zero value dari `string`, `bool`, dan pointer?
2. Kenapa `7 / 2` menghasilkan `3`, dan bagaimana mendapat `3.5`?
3. `len("héllo")` hasilnya 6, bukan 5. Kenapa?
4. Apa beda `'h'` dan `"h"` di Go?
5. Kapan `:=` tidak boleh dipakai?
