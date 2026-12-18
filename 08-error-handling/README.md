# 08 - Error Handling

Tujuan: menangani error di aplikasi berlapis (repository, service, handler) dengan cara yang idiomatis.

## Jalankan

```bash
make run p=08-error-handling
```

## Yang dipelajari

- **Tiga jenis error:** sentinel (`ErrTidakDitemukan`), tipe khusus (`*ErrValidasi`), dan tipe pembungkus (`*ErrDB` dengan `Unwrap`).
- **Wrapping:** `fmt.Errorf("konteks: %w", err)` menambah konteks tanpa membuang error asli.
- **`%w` vs `%v`:** `%w` menjaga rantai, `%v` hanya menyalin teksnya.
- **`errors.Is(err, target)`:** apakah error ini (atau yang dibungkusnya) sama dengan `target`.
- **`errors.As(err, &target)`:** apakah ada error bertipe tertentu di rantai, lalu ambil datanya.
- **`errors.Join`:** gabungkan banyak error, hasilnya `nil` kalau tidak ada.
- **`panic` dan `recover`:** untuk bug yang tidak terpulihkan, bukan alur biasa.
- **Jebakan typed nil:** mengembalikan pointer `nil` sebagai `error` menghasilkan error yang tidak `nil`.

## Aturan praktis

1. **Tambah konteks di tiap lapisan**, tapi jangan mengulang kata yang sudah ada di error asli.
2. **Jangan log lalu return.** Pilih salah satu. Biasanya error dikembalikan sampai lapisan paling luar, dan di sanalah dicatat atau diterjemahkan.
3. **Pakai `errors.Is` / `errors.As`**, bukan `==` atau mencocokkan teks pesan.
4. **Sentinel error** untuk kondisi yang perlu dibedakan pemanggil. **Tipe khusus** kalau pemanggil butuh data tambahan.
5. **Jangan `panic` untuk input salah** atau error biasa. Panic untuk kondisi yang seharusnya mustahil.

## Dibanding yang sudah kamu tahu

| NestJS / Laravel | Go |
|---|---|
| `class NotFoundException extends HttpException` | `var ErrTidakDitemukan = errors.New(...)` |
| exception filter / `Handler::render` | satu function seperti `statusDari(err)` |
| `catch (e) { if (e instanceof X) }` | `errors.As(err, &x)` |
| `new Error("msg", { cause: e })` | `fmt.Errorf("msg: %w", e)` |
| stack trace otomatis | tidak ada, konteks ditulis manual lewat wrapping |
| `Promise.allSettled` / kumpulkan error | `errors.Join` |

## Coba ubah

1. Ganti `%w` jadi `%v` di `ambilProfil`. Jalankan dan lihat bagian 5. Status berubah jadi apa, dan kenapa?
2. Hapus method `Unwrap` dari `ErrDB`. Apakah `errors.As(err, &edb)` masih berhasil? Apa yang berubah pada `errors.Unwrap(edb)`?
3. Ubah `statusDari` supaya `errors.As(err, &ev)` dicek sebelum `errors.Is(...)`. Apakah ada yang berubah untuk id 99?
4. Ganti `bagiAman(10, 0)` jadi memakai `float64`. Apakah masih panic? (Cari tahu hasil `10.0 / 0.0` di Go.)
5. Tambah sentinel `ErrDilarang` dan id `403` di `cariPengguna`, lalu tambahkan case di `statusDari` untuk membalas `403`.

## Tantangan

Buat `08-error-handling/transfer/main.go`:

1. `ErrSaldoKurang` (sentinel), `ErrRekeningTutup` (sentinel), dan `*ErrBatas` (tipe khusus dengan field `Batas float64`).
2. Function `tarik(saldo, jumlah float64, tutup bool) (float64, error)` yang mengembalikan salah satu error di atas, atau saldo baru.
3. Function `transfer(...)` yang memanggil `tarik` lalu membungkus errornya dengan `%w`.
4. Di `main`, loop beberapa skenario dan cetak pesan berbeda untuk tiap jenis error memakai `errors.Is` dan `errors.As`.

```bash
make run p=08-error-handling/transfer
```

## Pertanyaan untuk dicek pemahaman

1. Apa beda `errors.Is` dan `errors.As`? Kapan memakai masing-masing?
2. Kenapa `err == ErrTidakDitemukan` bernilai `false` padahal kita yakin penyebabnya itu?
3. Kenapa tidak boleh log error lalu juga mengembalikannya?
4. Kapan `panic` boleh dipakai?
5. Kenapa `buatSalah(false) == nil` bernilai `false`, dan bagaimana menghindarinya?
