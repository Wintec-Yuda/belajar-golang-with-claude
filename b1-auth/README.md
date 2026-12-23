# B1 - Login dan JWT

## Skenario
Di bonus, siapa pun bisa membaca dan menghapus todo siapa pun. Sekarang tiap user
punya akun, login, dan hanya melihat todo miliknya.

## Alur
```
register  -> password di-hash (bcrypt) -> disimpan
login     -> hash dicocokkan           -> server memberi token (JWT, berlaku 1 jam)
request   -> Authorization: Bearer TOKEN -> middleware memeriksa -> userID masuk context
query     -> ... WHERE user_id = $1
```
Server tidak menyimpan sesi: token yang bertanda tangan sah sudah cukup sebagai bukti.

## Menjalankan
```bash
make db
make dev p=b1-auth/cmd/api
```
```bash
curl -i -X POST localhost:8080/v1/auth/register -H 'Content-Type: application/json' -d '{"email":"budi@contoh.com","password":"rahasia123"}'
```
```bash
TOKEN=$(curl -s -X POST localhost:8080/v1/auth/login -H 'Content-Type: application/json' -d '{"email":"budi@contoh.com","password":"rahasia123"}' | sed 's/.*"access_token":"//; s/".*//')
```
```bash
curl -i -X POST localhost:8080/v1/todos -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"judul":"punyaku"}'
curl -i localhost:8080/v1/todos -H "Authorization: Bearer $TOKEN"
curl -i localhost:8080/v1/me -H "Authorization: Bearer $TOKEN"
curl -i localhost:8080/v1/todos
make test p=b1-auth a="-race"
```

## Konsep
| Konsep | Penjelasan |
|---|---|
| authentication vs authorization | "kamu siapa" (401) vs "boleh apa" (di sini: hanya milikmu) |
| bcrypt | hash satu arah, ber-salt, sengaja lambat; password asli tidak pernah disimpan |
| JWT | isi bisa dibaca siapa saja, tapi tidak bisa diubah tanpa secret |
| kunci algoritma | `WithValidMethods(HS256)`: jangan percaya algoritma dari token |
| pesan login sama | email salah dan password salah dijawab identik |
| 404, bukan 403 | todo orang lain diperlakukan seperti tidak ada |
| `user_id` dari token | tidak pernah dari body atau URL |
| `json:"-"` | field tidak pernah ikut terkirim |

## Bandingkan
| | NestJS | Laravel | Go |
|---|---|---|---|
| Hash | `bcrypt` | `Hash::make` | `bcrypt.GenerateFromPassword` |
| Token | `@nestjs/jwt` | Sanctum/Passport | `golang-jwt` |
| Lindungi route | `@UseGuards` | `middleware('auth')` | `protect(h.list)` |
| User saat ini | `req.user` | `auth()->id()` | `auth.UserID(ctx)` |

## Rusakkan (eksperimen)
1. Tempel token ke jwt.io (hanya token latihan). Apa yang terbaca? Kenapa password tidak boleh ditaruh di sana?
2. Ubah satu huruf token, lalu panggil `/v1/me`.
3. Jalankan server dengan `JWT_TTL=10s`, login, tunggu 11 detik.
4. Di `todo/postgres.go` fungsi `Get`, hapus syarat `user_id`, lalu `make test p=b1-auth`. Test mana yang gagal?
5. `make psql`, lalu `SELECT email, password_hash FROM b1_users;`. Daftarkan dua akun dengan password sama: apakah hash-nya sama?

## Tugas kecil
Tambah `PUT /v1/me/password` (butuh login): kirim password lama dan baru. Pikirkan:
apa yang terjadi pada token lama setelah password diganti?

## Yang belum ada
| Belum | Akibat |
|---|---|
| Rate limit (B4) | password bisa ditebak berulang-ulang |
| Refresh token | setelah 1 jam harus login lagi |
| Pencabutan token (logout) | token yang bocor berlaku sampai kedaluwarsa |
| HTTPS | token dan password terbaca di jaringan |
