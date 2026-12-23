# B4 - Rate limit dan timeout

## Skenario
Sejak B1, siapa pun bisa mencoba password ribuan kali. Dan satu klien bisa membanjiri
server dengan request.

## Mulai dari demo
```bash
make run p=b4-limit/demo
```
**Token bucket:** ember berisi token, terisi ulang dengan laju tetap. Tiap request
mengambil satu. Ember kosong = ditolak.

## Server
```bash
make db
make dev p=b4-limit/cmd/api
```
```bash
for i in 1 2 3 4 5 6 7; do curl -s -o /dev/null -w "%{http_code}\n" -X POST localhost:8080/v1/auth/login -H 'Content-Type: application/json' -d '{"email":"a@x.com","password":"salahsalah"}'; done
```
Lima kali 401, lalu 429.
```bash
make test p=b4-limit a="-race"
```

## Rate limit
| Konsep | Di kode |
|---|---|
| satu ember per IP | `map[string]*klien` + `Mutex` |
| batas umum | `umum.Middleware` (semua request, kecuali health check) |
| batas ketat | `ketat.Route` dipasang di login dan register |
| `429` + `Retry-After` | memberi tahu kapan boleh mencoba lagi |
| `Sweep` | satu goroutine + `time.Ticker`, membuang IP lama |
| `X-Forwarded-For` | tidak dipercaya: bisa dikarang klien |

## Timeout: lapisan yang sudah ada
| Lapisan | Diatur di | Melindungi dari |
|---|---|---|
| server HTTP | `ReadTimeout`, `WriteTimeout` di `main.go` | klien yang sangat lambat |
| per request | `httpx.Timeout` (`REQUEST_TIMEOUT`) | handler yang terlalu lama |
| database | `ctx` diteruskan ke pgx | query yang menggantung |
| job latar belakang | `worker.New(..., 10*time.Second)` | pengiriman email macet |
| shutdown | `SHUTDOWN_TIMEOUT` | server yang tidak mau berhenti |

Timeout hanya berlaku kalau `ctx` diteruskan **dan** diperiksa. `bcrypt` tidak menerima
context, jadi tidak bisa dibatalkan di tengah jalan.

## Bandingkan
| | NestJS | Laravel | Go |
|---|---|---|---|
| Rate limit | `@nestjs/throttler` | `throttle:5,1` | middleware + `x/time/rate` |

## Batas cara ini
- Hitungan ada di memori: hilang saat restart, dan tiap instance menghitung sendiri.
  Untuk banyak instance, simpan di Redis atau batasi di API gateway.
- Di belakang proxy, semua request terlihat dari satu IP (IP proxy).
- Dari laptop lewat Docker, semua request juga terlihat dari satu IP.
- Penyerang dengan banyak IP tetap bisa menebak pelan-pelan.

## Rusakkan (eksperimen)
1. Di demo, ubah `NewLimiter(1, 3)` jadi `NewLimiter(1, 10)`. Apa yang berubah?
2. Di `auth/handler.go`, lepas `limit(...)` dari login, lalu `make test p=b4-limit`.
3. Jalankan server dengan `-e AUTH_PER_MINUTE=60`. Berapa nilai `Retry-After`?
4. Hapus `l.mu.Lock()` dan `defer l.mu.Unlock()` di `Allow`, lalu jalankan test dengan `-race`.

## Tugas kecil
Batasi juga login **per email** (misalnya 10 per 15 menit). Pikirkan: apa risikonya
kalau orang lain sengaja memakai emailmu?
