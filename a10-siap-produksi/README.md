# A10 - Siap dijalankan sungguhan

## Skenario
Server sudah punya fitur, lapisan, test, dan database. Tapi belum layak dijalankan di
produksi. Tiga masalah nyata:
1. Pengaturan (port, alamat database) tertanam di kode.
2. Saat server dimatikan (deploy baru, `docker stop`, Ctrl+C), request yang sedang
   berjalan **terputus di tengah jalan**. Pengguna mendapat error, data bisa setengah tersimpan.
3. Koneksi lambat atau nakal bisa menahan server tanpa batas.

Ini juga tempat goroutine, channel, `select`, dan `context` (materi 10) dipakai untuk kasus nyata.

## Menjalankan
```bash
make db
make serve p=a10-siap-produksi
```
(`make serve`, bukan `make dev`: `air` mengatur sinyal dan restart sendiri, sehingga
percobaan shutdown di bawah tidak mencerminkan aslinya.)

### Melihat graceful shutdown
Terminal 2, kirim request yang memakan 5 detik:
```bash
curl http://localhost:8080/lambat
```
Segera (dalam 5 detik itu) tekan **Ctrl+C** di terminal server. Perhatikan:
- log: `sinyal berhenti diterima, mematikan server dengan sopan...`
- `curl` **tetap mendapat jawaban** `selesai setelah 5 detik`
- baru setelah itu: `server berhenti dengan bersih`

Pengaturan lain:
```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```
Menjalankan dengan pengaturan berbeda (tanpa menyentuh kode):
```bash
docker compose run --rm --service-ports -e STORE=memory go go run ./a10-siap-produksi
docker compose run --rm -e PORT=abc -e STORE=mysql go go run ./a10-siap-produksi
```
Test:
```bash
make test p=a10-siap-produksi a="-race -cover"
```

## Konsep
| Konsep | Penjelasan |
|---|---|
| konfigurasi dari environment | kode sama, pengaturan beda per lingkungan; rahasia (password) tidak masuk repo |
| fail fast | menolak start dengan pesan jelas lebih baik daripada rusak saat ada request |
| `errors.Join` | melaporkan banyak masalah sekaligus (materi 08) |
| `signal.NotifyContext` | mengubah sinyal OS (SIGINT = Ctrl+C, SIGTERM = `docker stop`) menjadi `context` |
| graceful shutdown | berhenti menerima koneksi baru, beri request aktif waktu selesai, baru mati |
| `go` + channel + `select` | `Serve` memblokir, jadi dijalankan di goroutine; `select` menunggu "server mati" atau "sinyal berhenti", mana duluan |
| `srv.Shutdown(ctx)` | cara sopan; `srv.Close()` = putus paksa |
| context shutdown dari `Background()` | context induk sudah dibatalkan; turunannya ikut batal dan `Shutdown` langsung menyerah |
| timeout server | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` melindungi dari koneksi lambat (slowloris) |
| `healthz` vs `readyz` | hidup (restart kalau gagal) vs siap (alihkan lalu lintas kalau gagal) |
| `atomic.Bool` | satu variabel dibaca dan ditulis dua goroutine tanpa Mutex |
| `main` memanggil `run()` | `log.Fatal` melewati `defer`; `run()` memastikan pool database ditutup |
| `go run` bukan program kita | di Docker, sinyal hanya sampai ke `go run`; di produksi, program kita sendiri yang jadi proses utama (B5) |

## Bandingkan
| | NestJS | Laravel (PHP-FPM) | Go |
|---|---|---|---|
| Konfigurasi | `ConfigModule` + `.env` | `.env` + `config()` | `os.Getenv` dibungkus `config.Load()` |
| Shutdown rapi | `app.enableShutdownHooks()` | dikelola PHP-FPM/web server | tulis sendiri (`Shutdown` + sinyal) |
| Health check | `@nestjs/terminus` | route manual | route manual |
| Server berjalan | satu proses Node | banyak proses PHP | satu proses, banyak goroutine |

## Rusakkan (eksperimen)
1. Jalankan tes graceful di atas, tapi tambahkan `SHUTDOWN_TIMEOUT=2s` lewat `-e`. Tekan Ctrl+C saat `/lambat` berjalan. Apa yang terjadi di log dan di `curl`? (menunggu 2 detik lalu memutus paksa)
2. Di `server.go` ubah `context.WithTimeout(context.Background(), batas)` menjadi `context.WithTimeout(ctx, batas)`. Jalankan `make test p=a10-siap-produksi`. Test mana yang gagal, dan kenapa request aktif terputus?
3. Ganti `srv.Shutdown(henti)` dengan `srv.Close()`. Ulangi percobaan Ctrl+C saat `/lambat`. Apa pesan `curl`?
4. `PORT=abc STORE=mysql`: berapa masalah yang dilaporkan, dan kenapa itu lebih nyaman daripada satu per satu?
5. `make db-down`, lalu `curl -i /healthz` dan `curl -i /readyz`. Kenapa keduanya sengaja dibedakan? Nyalakan lagi dengan `make db`: apakah `/readyz` pulih tanpa restart server?
6. Hapus `ReadHeaderTimeout`, lalu simulasikan koneksi yang tidak menyelesaikan header:
   ```bash
   (printf 'GET /healthz HTTP/1.1\r\nHost: x\r\n'; sleep 30) | nc localhost 8080
   ```
   Dengan timeout 5 detik koneksi diputus server; tanpanya, ia menggantung. (Butuh `nc` di terminal laptop; di Docker, port 8080 sudah dipublikasikan.)
7. Ganti `atomic.Bool` jadi `bool` biasa, lalu `make test p=a10-siap-produksi a="-race"`. Apakah test yang ada mendeteksinya? Kenapa belum (dan apa test yang akan memancingnya)?

## Tugas kecil
Tambahkan pengaturan `READ_TIMEOUT` ke `config.Config` (bawaan 10s, format seperti `SHUTDOWN_TIMEOUT`),
pakai di `http.Server`, dan tulis test untuk nilai bawaan, nilai valid, dan nilai tidak valid.

## Cek paham
1. Apa yang terjadi pada request yang sedang berjalan saat server dimatikan, tanpa dan dengan graceful shutdown?
2. Kenapa context batas waktu untuk `Shutdown` dibuat dari `context.Background()`, bukan dari `ctx`?
3. Apa gunanya `select` di `serve()`, dan apa yang terjadi kalau hanya menunggu `ctx.Done()`?
4. Kenapa `/healthz` tidak memeriksa database, tapi `/readyz` memeriksanya?
5. Kenapa `main()` hanya memanggil `run()` dan tidak berisi logika?
6. Kenapa password tidak boleh dicetak ke log, dan bagaimana kode ini menghindarinya?

## Selesai Proyek A
Dari `net/http` kosong sampai: JSON, CRUD, lapisan, middleware, test, Postgres, shutdown rapi.
Yang belum: login (JWT), pagination, background job (worker pool + channel), rate limit, deploy.
Itu isi Proyek B.
