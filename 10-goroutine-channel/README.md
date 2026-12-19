# 10 - Goroutine dan Channel

Tujuan: menjalankan pekerjaan secara konkuren dengan aman, dan memahami alat bawaan Go untuk itu.

## Jalankan

```bash
make run p=10-goroutine-channel
```

Untuk melihat **data race** terdeteksi, jalankan versi yang sengaja tidak aman dengan race detector:

```bash
make race p=10-goroutine-channel a="-tidakaman"
```

## Yang dipelajari

- **Goroutine:** `go f()` menjalankan `f` secara konkuren. Sangat ringan, ribuan itu biasa.
- **`sync.WaitGroup`:** `Add` sebelum `go`, `Done` di dalam goroutine, `Wait` untuk menunggu. Kalau `main` selesai, semua goroutine ikut mati.
- **Data race:** dua goroutine mengakses variabel yang sama, minimal satu menulis, tanpa pengaman. Hasilnya tidak bisa diprediksi.
- **Pengaman:** `sync.Mutex` (kunci) atau `sync/atomic` (operasi atomik untuk angka sederhana).
- **Channel:** pipa bertipe. Tanpa buffer: pengirim dan penerima saling menunggu. Dengan buffer: kirim baru menunggu kalau penuh.
- **`close` dan `range`:** pengirim menutup channel, penerima `range` sampai habis. `v, ok := <-ch` mendeteksi channel tertutup.
- **Arah channel:** `<-chan T` hanya baca, `chan<- T` hanya tulis. Compiler membantu mencegah salah pakai.
- **Worker pool:** beberapa worker membaca satu channel `jobs`, menulis ke channel `results`.
- **`select`:** menunggu beberapa channel, dengan `time.After` untuk timeout dan `default` agar tidak menunggu.
- **`context`:** pembatalan dan timeout yang bisa diteruskan ke function dan goroutine lain.

## Aturan praktis

1. **Yang membuat channel, yang menutupnya.** Penerima tidak boleh `close`.
2. **Jangan membuat goroutine tanpa tahu kapan ia berhenti.** Goroutine yang tidak berhenti = kebocoran memori.
3. **Selalu jalankan `-race` saat menguji kode konkuren.** Race tidak selalu terlihat di hasil biasa.
4. **Mutex untuk melindungi data, channel untuk memindahkan data.** Pilih yang paling sederhana.
5. **`context` sebagai parameter pertama** function yang bisa lama atau memanggil jaringan/database.
6. **Deadlock:** semua goroutine menunggu. Go mendeteksi kalau semuanya macet dan program berhenti dengan `fatal error: all goroutines are asleep`.

## Dibanding yang sudah kamu tahu

| Node.js | Go |
|---|---|
| satu thread + event loop | banyak goroutine, dijadwalkan ke banyak thread |
| `async` / `await` / `Promise` | goroutine + channel, kode ditulis seperti biasa (sinkron) |
| `Promise.all([...])` | `WaitGroup` atau `errgroup` |
| `Promise.race` / `AbortController` | `select` / `context` |
| tidak ada data race di JS biasa | data race itu **mungkin**, perlu mutex/atomic |
| `worker_threads`, queue (Bull) | worker pool dengan channel |
| Laravel queue / job | goroutine + channel di dalam satu proses |

## Coba ubah

1. Hapus `wg.Wait()` di bagian 1. Apa yang tercetak? Kenapa?
2. Hapus `mu.Lock()` dan `mu.Unlock()` di bagian 2, lalu jalankan dengan `make race p=10-goroutine-channel`. Baca laporan race-nya.
3. Di bagian 4, tambahkan `buf <- 3` sebelum `fmt.Println`. Baca pesan deadlock-nya.
4. Di bagian 5, hapus `defer close(ch)` di `produsen`. Apa yang terjadi di loop `range`?
5. Di bagian 6, ubah jumlah worker jadi 1, lalu jadi 6. Hasilnya tetap sama, tapi apa yang berubah dari sisi waktu? (Coba bungkus dengan `time.Now()` dan `time.Since`.)
6. Di bagian 7, ubah timeout jadi `200 * time.Millisecond`. Pesan mana yang tercetak sekarang?

## Tantangan

Buat `10-goroutine-channel/unduh/main.go`:

1. Daftar 8 "URL" berupa string (tidak perlu jaringan sungguhan).
2. Function `unduh(ctx context.Context, url string) (string, error)` yang `select` antara `time.After` (lama acak 10-80 ms, pakai `math/rand`) dan `ctx.Done()`.
3. Jalankan semuanya **bersamaan** dengan paling banyak **3 sekaligus** (worker pool atau channel sebagai semaphore).
4. Beri timeout total 100 ms lewat `context.WithTimeout`. Cetak berapa yang sukses dan berapa yang dibatalkan.
5. Pastikan `make race` bersih.

```bash
make race p=10-goroutine-channel/unduh
```

## Pertanyaan untuk dicek pemahaman

1. Kenapa tanpa `wg.Wait()` program kadang tidak mencetak apa-apa?
2. Apa beda channel dengan buffer dan tanpa buffer?
3. Siapa yang sebaiknya menutup channel, pengirim atau penerima? Kenapa?
4. Kenapa hasil worker pool diurutkan dulu sebelum dicetak?
5. Kapan memakai `Mutex`, dan kapan channel?
6. Apa gunanya `context`, dan kenapa biasanya jadi parameter pertama?
