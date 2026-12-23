# B3 - Pekerjaan latar belakang (worker pool)

## Skenario
Setelah register, kirim email selamat datang. Mengirim email butuh beberapa detik.
User tidak perlu menunggu itu.

## Mulai dari demo (baca ini dulu)
```bash
make run p=b3-worker/demo
```
30 baris di `demo/main.go`: satu channel sebagai antrean, dua goroutine sebagai pekerja.
Perhatikan 5 tugas selesai dalam 3 detik, bukan 5.

## Server
```bash
make db
make dev p=b3-worker/cmd/api
```
```bash
curl -i -X POST localhost:8080/v1/auth/register -H 'Content-Type: application/json' -d '{"email":"sari@contoh.com","password":"rahasia123"}'
```
Response datang dulu, log `email terkirim` muncul sekitar 3 detik kemudian.
```bash
make test p=b3-worker a="-race"
```

## Alur
```
register -> simpan user -> Submit(tugas) -> balas 201
                              |
                          [ channel: antrean ]
                              |
                     pekerja 1, 2, 3 -> kirim email
```

## Konsep
| Konsep | Di kode |
|---|---|
| goroutine = pekerja | `p.wg.Go(...)` di `New` |
| channel = antrean | `jobs chan Job`, berbuffer |
| `for job := range ch` | menunggu tugas, berhenti saat channel ditutup dan kosong |
| `close(ch)` | "tidak ada tugas baru"; mengirim setelah ditutup = panic |
| `select` + `default` | antrean penuh: kembali dengan error, tidak macet |
| `WaitGroup` | menunggu semua pekerja selesai |
| `recover` di pekerja | panic di goroutine sendiri mematikan seluruh program |
| context sendiri | `r.Context()` batal begitu response terkirim |
| urutan shutdown | HTTP, antrean, database |

## Bandingkan
| | NestJS | Laravel | Go (di sini) |
|---|---|---|---|
| Antrean | BullMQ + Redis | Queue + Redis/DB | channel di memori |
| Pekerja | processor | `queue:work` (proses terpisah) | goroutine di proses yang sama |
| Tugas saat crash | aman di Redis | aman di Redis/DB | **hilang** |

Channel cocok untuk tugas yang boleh hilang atau bisa diulang. Kalau tidak boleh hilang
(pembayaran, invoice), pakai antrean yang tersimpan: tabel outbox di database, Redis, atau message broker.

## Rusakkan (eksperimen)
1. Di demo, ubah jumlah pekerja jadi 1, lalu 5. Berapa lama totalnya?
2. Di demo, hapus `close(antrean)`. Apa pesan errornya?
3. Di demo, ubah `make(chan string, 10)` jadi `make(chan string)`. Kapan "semua tugas sudah masuk antrean" tercetak?
4. Jalankan server dengan `-e WORKERS=1 -e QUEUE_SIZE=1`, daftar beberapa akun cepat-cepat. Apa yang muncul di log?
5. Daftar, lalu langsung Ctrl+C. Apa urutan log-nya? (gunakan `make serve`, bukan `make dev`)

## Tugas kecil
Ulangi pengiriman sampai 3 kali kalau `Send` gagal, dengan jeda yang makin lama.
Pastikan jedanya berhenti kalau `ctx` dibatalkan (petunjuk: `select` dengan `time.After`).
