# 01 - Hello

Tujuan: paham struktur program Go paling dasar dan cara menjalankannya.

## Jalankan

```bash
make run p=01-hello
make run p=01-hello a="-nama=Yuda -bahasa=en"
make run p=01-hello a="-nama=Yuda lain arg"
```

## Yang dipelajari

- `package main` dan `func main()` sebagai titik masuk.
- `import` dan aturan: import yang tidak dipakai = error.
- Function: tipe ditulis setelah nama, `func sapa(nama string) string`.
- `:=` (deklarasi pendek) vs `var`.
- Huruf besar = exported, huruf kecil = private.
- `fmt`, `strings`, `flag`, `os` dari standard library.
- Satu `go.mod` di root = satu modul, tiap folder adalah package/program sendiri.

## Dibanding yang sudah kamu tahu

- Tidak ada `;`, tidak ada `class`, tidak ada `try/catch`.
- Compiled: `go run` meng-compile lalu menjalankan. `go build` menghasilkan satu binary tanpa dependency runtime.
- Formatting baku: `gofmt` (`make fmt`). Tidak ada debat tab vs spasi.

## Coba ubah

1. Hapus salah satu import yang dipakai. Baca pesan errornya.
2. Ubah `:=` jadi `=` pada `pesan := ...`. Baca errornya.
3. Ganti `sapa` jadi `Sapa` (huruf besar). Apa yang berubah? (Jawab: di file ini tidak ada efek, tapi artinya apa?)

## Tantangan

Tambah bahasa ketiga (misal `jv` untuk Jawa) di function `sapa`, lalu tambah flag `-ulang` (int) yang mencetak sapaan sebanyak itu kali. Petunjuk: `flag.Int` dan `for i := 0; i < n; i++`.

## Pertanyaan untuk dicek pemahaman

1. Kenapa `flag.String` dipakai dengan `*nama`?
2. Apa beda `var x int` dan `x := 0`?
3. Kenapa `sapa` tidak bisa dipakai dari package lain?
