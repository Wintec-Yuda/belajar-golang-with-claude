# 09 - Pointer

Tujuan: memahami kapan dan kenapa pakai pointer, bukan sekadar sintaksnya.

## Jalankan

```bash
make run p=09-pointer
```

## Yang dipelajari

- **`&x`** = alamat `x`, **`*p`** = isi yang ditunjuk `p`, **`*T`** = tipe "pointer ke T".
- **Semua nilai disalin saat dioper**, termasuk struct besar. Pointer menyalin alamatnya saja.
- **Auto-deref:** `t.X` bekerja untuk `Titik` maupun `*Titik`.
- **Membuat pointer:** `&T{...}` (paling sering), `new(T)`, atau `&variabel`.
- **`nil` pointer:** membaca atau menulis lewat `nil` = panic. Cek `p != nil` kalau mungkin kosong.
- **Pointer sebagai opsional:** `*int` bisa `nil` ("tidak diisi"), sedangkan `int` tidak bisa dibedakan dari `0`.
- **Slice dan map** sudah menunjuk ke data. Mengubah isinya terlihat oleh pemanggil, tapi `s = nil` atau `append` di dalam function tidak (kecuali lewat `*[]int`).
- **`[]T` vs `[]*T`:** `range` pada `[]T` memberi salinan, pada `[]*T` memberi pointer ke aslinya.
- **Variabel loop** sejak Go 1.22 punya salinan sendiri tiap iterasi.

## Kapan pakai pointer?

Pakai pointer kalau:

1. Function atau method **harus mengubah** nilai aslinya.
2. Struct **besar** dan menyalinnya berulang itu boros.
3. Perlu menandai **"tidak ada nilai"** (`nil`), misalnya kolom nullable dari database atau field JSON opsional.
4. Salah satu method struct sudah pakai pointer receiver. **Samakan semuanya** supaya konsisten.

Jangan pakai pointer hanya karena "kelihatan efisien". Untuk `int`, `string`, `bool`, dan struct kecil, nilai biasa lebih sederhana dan sering lebih cepat. Pointer juga menambah risiko `nil`.

Nilai kecil yang tidak perlu diubah: **by value**. Struct yang berisi state atau diubah method: **pointer**.

## Dibanding yang sudah kamu tahu

| JS / PHP | Go |
|---|---|
| objek dan array selalu referensi | struct disalin, referensi harus ditulis eksplisit (`&`) |
| `null` / `undefined` bisa di mana saja | hanya pointer, slice, map, interface, channel, function yang bisa `nil` |
| `obj.field` untuk semua | `p.field` juga untuk pointer, Go otomatis dereference |
| nullable kolom DB: `string \| null` | `*string` atau `sql.NullString` |

## Coba ubah

1. Hapus `&` di `geser(&t, 5)`. Baca pesan errornya.
2. Di bagian 5, hapus pengecekan dan panggil `kosong.X` langsung di `main` (tanpa `aman`). Lihat output panic lengkapnya.
3. Di `resetSalah`, ganti jadi `s = append(s, 1)`. Apakah pemanggil melihat perubahan? Lalu coba `s[0] = 1` setelahnya.
4. Di bagian 8, ubah `for _, v := range nilai` jadi `for i := range nilai { nilai[i].X = 99 }`.
5. Di `tukar`, ganti `*a, *b = *b, *a` menjadi `a, b = b, a`. Apakah `m` dan `n` tertukar? Kenapa?

## Tantangan

Buat `09-pointer/daftar/main.go` berisi linked list sederhana:

1. `type Node struct { Nilai int; Berikut *Node }`
2. `type Daftar struct { kepala *Node; panjang int }`
3. Method `Tambah(nilai int)` (tambah di akhir), `Cetak()`, dan `Balik()` (membalik urutan, tanpa membuat node baru).
4. Di `main`, tambahkan 1 sampai 5, cetak, balik, cetak lagi.

Petunjuk untuk `Balik`: pakai tiga pointer (`sebelum`, `sekarang`, `berikut`) dan loop sampai `sekarang == nil`.

```bash
make run p=09-pointer/daftar
```

## Pertanyaan untuk dicek pemahaman

1. Kenapa `tambahNilai(a)` tidak mengubah `a`, tapi `tambahPtr(&a)` mengubahnya?
2. Apa beda `Profil{Umur: nil}` dan `Profil{Umur: &nol}`? Kenapa tidak cukup pakai `int`?
3. Kenapa `resetSalah(s)` tidak berpengaruh, padahal `ubahIsi(s)` berpengaruh?
4. Apa yang terjadi kalau `kosong.X` dipanggil saat `kosong` bernilai `nil`?
5. Kapan sebaiknya tidak memakai pointer?
