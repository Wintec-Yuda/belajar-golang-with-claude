# A6 - Memisahkan lapisan

## Skenario
Di A5 semuanya sudah jalan, tapi bayangkan menambah database (A9), validasi
lebih banyak, dan auth (B1). Kalau semua menumpuk di handler, tiap perubahan
menyentuh banyak tempat. Langkah ini hanya **menata ulang** kode, perilaku API
sama.

## Menjalankan
```bash
make dev p=a6-lapisan
```
Coba semua `curl` dari A5. Hasilnya sama. Satu yang baru:
```bash
curl -i -X POST http://localhost:8080/todos -d '{"judul":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}'
```

## Peta file
| File | Tugas | Boleh tahu HTTP? |
|---|---|---|
| `main.go` | merakit store -> service -> handler, menyalakan server | ya |
| `todo/handler.go` | baca request, tulis response, menerjemahkan error ke status | ya |
| `todo/service.go` | validasi dan aturan bisnis | **tidak** |
| `todo/store.go` | menyimpan data (interface `Store` + `MemoryStore`) | **tidak** |
| `todo/model.go` | bentuk data `Todo`, `Input` | tidak |

## Konsep
| Konsep | Penjelasan |
|---|---|
| package sendiri | folder `todo/` = satu package; di luar dipanggil `todo.NewService(...)` |
| exported | huruf besar bisa dipakai dari package lain, huruf kecil rahasia package |
| interface `Store` | Service bergantung pada kemampuan ("bisa simpan todo"), bukan pada implementasi |
| error murni di service | `ErrNotFound`, `*ErrValidasi`: tidak mengenal 404/400 |
| `errors.Is` / `errors.As` | handler memeriksa jenis error untuk memilih status (materi 08) |
| merakit manual | tidak ada DI container; urutan pembuatan ditulis di `main` |

## Bandingkan
| | NestJS | Laravel | Go |
|---|---|---|---|
| Controller | `@Controller` | Controller | `Handler` |
| Service | `@Injectable` Service | Service class | `Service` |
| Repository | Repository / TypeORM | Eloquent / Repository | `Store` (interface) |
| Merakit | DI container otomatis | service container | manual di `main` |
| Error ke HTTP | exception filter | exception handler | `kirimErrorService` |

## Rusakkan (eksperimen)
1. Di `main.go`, setelah baris `svc := ...`, tambahkan `svc.store.Daftar()`. Kenapa tidak bisa dikompilasi? (`store` huruf kecil = tidak exported, dan `main.go` ada di package lain). Lalu coba hal yang sama di `handler.go` (`h.svc.store.Daftar()`): kali ini jalan, karena `handler.go` satu package (`todo`) dengan `service.go`. Di Go, "rahasia" berlaku per **package**, bukan per file atau per class.
2. Di `handler.go`, hapus `case errors.Is(err, ErrNotFound)` dari `kirimErrorService`. Apa status untuk `/todos/99` sekarang (petunjuk: error itu jatuh ke `default`)? Lihat juga log server: pesan apa yang tercatat, dan pesan apa yang diterima klien? Kenapa detail error tidak boleh bocor ke klien?
3. Buat `MemoryStore` kehilangan method `Hapus` (beri komentar). Apa pesan error kompilasinya? Siapa yang menolak?
4. Ubah batas judul di `service.go` jadi 10. Apakah handler perlu diubah? (satu aturan, satu tempat)
5. Di `main.go`, tukar urutan: buat `handler` sebelum `svc`. Kenapa tidak bisa?

## Tugas kecil
Buat `FakeStore` di `todo/` yang mengimplementasikan `Store` dengan data tetap
(satu todo saja). Ganti `todo.NewMemoryStore()` di `main.go` dengan fake itu dan
jalankan. Perhatikan: tidak ada satu baris pun di `Service` atau `Handler` yang
berubah. Itu gunanya interface, dan di A8 kita memakainya untuk testing.

## Cek paham
1. Kenapa `Service` tidak boleh mengembalikan status 404 langsung?
2. Apa untungnya `Service` menerima interface `Store`, bukan `*MemoryStore`?
3. Siapa yang menentukan `MemoryStore` yang dipakai, dan di mana?
4. Kalau besok ada aturan "judul tidak boleh sama", di file mana ditambahkan?
