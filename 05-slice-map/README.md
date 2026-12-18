# 05 - Slice dan Map

Tujuan: menguasai dua struktur data yang paling sering dipakai, dan mengenali jebakannya.

## Jalankan

```bash
make run p=05-slice-map
```

## Yang dipelajari

- **Array vs slice:** array panjangnya tetap dan disalin penuh. Slice adalah "jendela" ke sebuah array.
- **`len` dan `cap`:** jumlah elemen vs kapasitas array di belakangnya.
- **`append`** mengembalikan slice baru. Selalu `s = append(s, x)`.
- **Memotong `s[a:b]` tidak menyalin.** Pakai `slices.Clone` kalau butuh salinan.
- **Package `slices`:** `Sort`, `Contains`, `Delete`, `Clone`.
- **Map:** tambah, `delete`, comma ok (`v, ok := m[k]`), urutan iterasi acak.
- **Nil map** bisa dibaca, tapi panic kalau ditulis.

## Dibanding yang sudah kamu tahu

| JS / PHP | Go |
|---|---|
| `arr.push(x)` | `s = append(s, x)` |
| `arr.slice(1, 3)` (salinan) | `s[1:3]` (berbagi memori) |
| `arr.includes(x)` | `slices.Contains(s, x)` |
| `arr.map / filter` | loop `for` biasa |
| `"k" in obj` / `isset` | `v, ok := m["k"]` |
| urutan key terjaga | urutan map acak |

## Coba ubah

1. Di bagian 4, ganti `asli[0:2]` (pada `potong`) jadi `asli[0:2:2]`. Apa yang berubah setelah `append`? (Angka ketiga membatasi `cap`.)
2. Ganti `map[string]int{}` di `hitung` jadi `var hitung map[string]int`. Jalankan dan baca panic-nya.
3. Akses `data[10]`. Error saat compile atau saat jalan?
4. Di bagian 9, ganti dengan `for nama, u := range umur`, tambah beberapa key, lalu jalankan berkali-kali.
5. Di bagian 2, ubah loop jadi 10 kali dan amati pola pertumbuhan `cap`.

## Tantangan

Buat `05-slice-map/nilai/main.go`:

1. Punya `map[string]int` berisi nama siswa dan nilai (minimal 5).
2. Buat function `lulus(data map[string]int, batas int) []string` yang mengembalikan nama dengan nilai >= batas, **terurut abjad**.
3. Buat function `rataRata(data map[string]int) (float64, error)` yang mengembalikan error kalau map kosong.
4. Batas lulus diambil dari flag `-batas`.

```bash
make run p=05-slice-map/nilai a="-batas=75"
```

## Pertanyaan untuk dicek pemahaman

1. Kenapa harus `s = append(s, x)`, bukan cukup `append(s, x)`?
2. Kenapa mengubah `potong` ikut mengubah `asli`?
3. Bagaimana membedakan key yang tidak ada dengan key yang nilainya `0`?
4. Kenapa urutan `range` pada map tidak boleh diandalkan?
