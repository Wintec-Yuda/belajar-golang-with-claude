# Perubahan dari a-bonus ke B1

| Yang berubah | a-bonus | B1 |
|---|---|---|
| Siapa boleh mengakses todo | semua orang | hanya user yang login, hanya todo miliknya |
| Folder baru | - | `internal/auth/` (register, login, token, middleware) |
| Route baru | - | `POST /v1/auth/register`, `POST /v1/auth/login`, `GET /v1/me` |
| Route todo | terbuka | dibungkus `auth.Require` |
| `Repository` todo | `Get(ctx, id)` | `Get(ctx, userID, id)`: semua query menyaring `user_id` |
| Tabel | `bonus_todos` | `b1_users`, `b1_todos` (dengan `user_id`) |
| Pengaturan | - | `JWT_SECRET` (wajib, min 32 byte), `JWT_TTL` (bawaan 1h) |
| Dependensi | pgx | + `golang.org/x/crypto/bcrypt`, `github.com/golang-jwt/jwt/v5` (`go.mod` jadi Go 1.26) |

Cari komentar `// BARU:`.
