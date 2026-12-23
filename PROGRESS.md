# Progress Belajar Golang

Latar belakang: sudah bisa backend (NestJS, Node, Laravel). Fokus: backend/API di Go.
Metode fase 1 (materi 01-09): 1 folder = 1 materi, jalankan dulu, baca kode, tanya, kerjakan tantangan.
Metode fase 2 (mulai 2026-12-19): belajar lewat PROYEK REST API yang tumbuh bertahap. Tiap langkah = 1 folder utuh yang bisa dijalankan, 1 masalah baru, 1 konsep baru.

## Daftar materi

| # | Materi | Status | Tanggal selesai |
|---|--------|--------|-----------------|
| 01 | hello: package, import, func main, modul, flag | selesai | 2026-12-16 |
| 02 | variabel, tipe data, konstanta, zero value | selesai | 2026-12-16 |
| 03 | control flow: if, for, switch | selesai | 2026-12-17 |
| 04 | function: multiple return, error sebagai nilai | selesai | 2026-12-17 |
| 05 | slice dan map | selesai | 2026-12-19 |
| 06 | struct dan method | selesai | 2026-12-19 |
| 07 | interface | selesai | 2026-12-19 |
| 08 | error handling: wrap, custom error | selesai | 2026-12-19 |
| 09 | pointer | selesai | 2026-12-19 |
| 10 | goroutine dan channel (versi daftar fitur) | dialihkan | dipelajari lewat kasus di Proyek A (langkah A5, A10) dan Proyek B |

## Fase 2: Proyek bertahap (REST API)

### Proyek A: API Todo (hanya standard library, Go 1.22+)

| Langkah | Folder | Masalah yang dipecahkan | Konsep baru | Status |
|---|---|---|---|---|
| A1 | `a1-ping` | Server hidup dan menjawab | `net/http`, handler, `ListenAndServe`, Docker port | selesai (2026-12-20) |
| A2 | `a2-daftar` | Menampilkan daftar todo | struct tag, `encoding/json`, header, slice | selesai (2026-12-20) |
| A3 | `a3-detail` | Ambil satu todo, kalau tidak ada 404 | routing `GET /todos/{id}`, `PathValue`, error ke status | selesai (2026-12-20) |
| A4 | `a4-tambah` | Membuat todo dari JSON | decode body, validasi, 201, 400 | selesai (2026-12-20) |
| A5 | `a5-crud` | Ubah dan hapus todo, lalu server diserang banyak request | PUT/PATCH/DELETE, **data race**, `Mutex`, `make race` | selesai (2026-12-21) |
| A6 | `a6-lapisan` | Kode menumpuk di handler | pisah handler/service/repository, interface (materi 07), error terpusat (materi 08) | selesai (2026-12-21) |
| A7 | `a7-middleware` | Perlu log, recover, request ID | middleware, `context` per request | selesai (2026-12-21) |
| A8 | `a8-test` | Takut mengubah kode | `testing`, table-driven, `httptest`, repository palsu | selesai (2026-12-21) |
| A9 | `a9-postgres` | Data hilang saat server mati | `database/sql`, Postgres di docker compose, migrasi | selesai (2026-12-21) |
| A10 | `a10-siap-produksi` | Dijalankan sungguhan | config dari env, graceful shutdown (sinyal, `context`, goroutine) | selesai (2026-12-22) |

### Proyek B: lanjutan (dirinci setelah A selesai)

- B1 `b1-auth` autentikasi (user, hash password, JWT) dan middleware auth: **selesai (2026-12-24)**
- B2 `b2-query` pagination, pencarian, sorting, total data: **selesai (2026-12-24)**
- B3 `b3-worker` worker pool dan channel untuk pekerjaan latar belakang (email selamat datang): **selesai (2026-12-24)**
- B4 `b4-limit` rate limit (umum dan login) serta lapisan timeout: **selesai (2026-12-24)**
- B5 `b5-deploy` deploy: image produksi, compose + HTTPS (Caddy), healthcheck, rahasia, CI: **selesai (2026-12-24)**

### Ritme tiap langkah

1. **Skenario:** masalah apa yang kita hadapi sekarang.
2. ~~Prediksi~~ (dihapus sejak A4 atas permintaan; bertanya langsung kalau bingung).
3. **Jalankan dan coba** (lewat `curl`, tersedia di README tiap langkah).
4. **Baca kode:** bagian yang baru ditandai `// BARU:`, plus `PERUBAHAN.md` berisi apa saja yang beda dari langkah sebelumnya.
5. **Rusakkan:** 2-3 eksperimen sengaja bikin error.
6. **Tugas kecil:** tambah sesuatu sendiri (mis. field `prioritas`).
7. **Cek paham:** jelaskan dengan kata sendiri, lalu dicatat dan lanjut.

## Yang sudah paham

- **01 hello:** struktur program (`package main`, `func main`), import, function dengan tipe setelah nama, `:=` vs `var`, huruf besar = exported. `flag.String` mengembalikan pointer (`*string`) yang diisi saat `flag.Parse()`, nilainya diambil dengan `*nama`.
- **02 variabel & tipe:** zero value (`0`, `""`, `false`, `nil`), tiga cara deklarasi, variabel tak terpakai = error, konversi tipe harus eksplisit, `7/2` = 3 (integer), overflow wrap diam-diam, `len` string = byte (rune = karakter), `iota` untuk enum/satuan, shadowing dengan `:=` di blok baru.
- **03 control flow:** `if` tanpa kurung (kondisi harus boolean), `if` dengan statement awal, hanya ada `for` (klasik, while, tanpa akhir, range), `switch` otomatis berhenti (`fallthrough` untuk lanjut), switch tanpa ekspresi, label untuk `break` loop bersarang, tidak ada ternary.
- **04 function & error:** multiple return, named return, `error` sebagai return terakhir (hanya untuk function yang bisa gagal), `errors.New` / `fmt.Errorf` + `%w` / `errors.Is`, variadic, function sebagai nilai, closure, `defer` (LIFO).
- **05 slice & map:** array disalin penuh, slice = jendela ke array (`len`/`cap`), `s = append(s, x)` wajib ditampung, `s[a:b]` berbagi memori (pakai `slices.Clone` untuk salinan), package `slices`, map dengan comma ok, urutan iterasi map acak, nil map panic saat ditulis.
- **06 struct & method:** struct dan zero value, `NewXxx` sebagai constructor (`(*T, error)`), value receiver (salinan, baca saja) vs pointer receiver (mengubah aslinya), `range` menyalin struct, elemen map tidak bisa diubah langsung, `String()` dipanggil otomatis oleh `fmt`, embedding sebagai pengganti `extends`, struct tag untuk JSON.
- **07 interface:** dipenuhi implisit (tanpa `implements`), polimorfisme lewat `[]Interface`, type assertion `v, ok := x.(T)` dan type switch, `error` adalah interface (`Error() string`), interface untuk menukar implementasi (asli vs palsu untuk testing), pointer receiver hanya dimiliki `*T`, interface kecil seperti `io.Writer`, interface berisi nil pointer != `nil`.
- **08 error handling:** sentinel error, tipe error khusus, tipe pembungkus dengan `Unwrap`, `fmt.Errorf("...: %w")` menjaga rantai (`%v` memutusnya), `errors.Is` / `errors.As` / `errors.Join`, tambah konteks di tiap lapisan dan terjemahkan error di satu tempat, jangan log lalu return, `panic`/`recover` hanya untuk kondisi tak terpulihkan, jebakan typed nil (kembalikan `nil` literal).
- **09 pointer:** `&x` / `*p` / `*T`, semua nilai disalin saat dioper, pointer menyalin alamat saja, auto-deref untuk struct, `&T{}` dan `new`, nil pointer deref = panic, `*T` sebagai nilai opsional (beda dari zero value), slice/map berisi pointer tapi `append`/reassign di dalam function tidak terlihat, `[]T` vs `[]*T` pada `range`, variabel loop per-iterasi sejak Go 1.22, pakai pointer hanya bila perlu mengubah/struct besar/opsional.
- **A1 ping:** handler = function biasa `(w, r)` yang menulis ke `w` (tidak ada return value jadi response), status default 200 kalau `WriteHeader` tidak dipanggil, status tidak bisa diubah setelah header terkirim, `http.Error` wajib diikuti `return`, pola `"GET /ping"` (Go 1.22+) membuat `ServeMux` menjawab 404 dan 405 (+ header `Allow`) otomatis, query string lewat `r.URL.Query().Get`, `air` untuk hot reload.
- **A2 daftar:** struct tag `json:"nama"` menentukan nama field di JSON, field huruf kecil (unexported) hilang diam-diam dari JSON, `json.NewEncoder(w).Encode(x)`, `Content-Type: application/json` harus diset sebelum menulis body (kalau tidak, Go menebak `text/plain`), slice `nil` jadi `null` sedangkan `[]T{}` jadi `[]`.
- **A3 detail:** pola `"GET /todos/{id}"`, `r.PathValue("id")` selalu string, `strconv.Atoi` mengembalikan `(int, error)`, 400 (bentuk request salah) vs 404 (bentuk benar, data tidak ada), 404 dari `ServeMux` berbentuk `text/plain` sedangkan 404 buatan sendiri JSON (akan diseragamkan di A7), helper `kirimJSON`/`kirimError` dengan urutan header -> status -> body.
- **A4 tambah:** `json.NewDecoder(r.Body).Decode(&input)` (perlu `&` agar variabel terisi), struct input terpisah dari model (klien tidak menentukan `id`/`selesai`), validasi manual (`strings.TrimSpace`), 201 Created + header `Location`, id dibuat server, `append` wajib ditampung. Data hilang saat server restart (masih di memori), dan akses bersamaan belum aman (bahan A5).
- **A5 crud + data race:** `PUT`/`DELETE` (204 tanpa body), mengubah elemen slice lewat index (bukan salinan dari `range`), `slices.Delete`. Server Go menjalankan tiap request di goroutine sendiri (otomatis, `go c.serve(...)` di `net/http`), jadi data bersama (variabel di luar handler) yang diubah wajib dikunci: `sync.Mutex` dengan `Lock()` + `defer Unlock()`, baca juga dikunci kalau ada yang menulis, kembalikan salinan (`slices.Clone`) agar tidak dibaca di luar kunci. Goroutine = mirip async tapi benar-benar paralel dan tanpa sintaks `async`/`await`. `make serve-race` + `beban.sh` untuk melihat `DATA RACE`. Dengan database (A9) penguncian data diurus database.
- **A6 lapisan:** Handler (HTTP) -> Service (aturan bisnis, tidak tahu HTTP) -> Store (data, lewat interface), `func (h *Handler) x()` = method dengan receiver pointer (`h` seperti `this`), dependency injection manual lewat constructor (`NewService(store Store)`) dan dirakit di `main`, satu package = banyak file yang saling terlihat tanpa import (rahasia per package, bukan per file), error murni di service (`ErrNotFound`, `*ErrValidasi`) diterjemahkan ke status di satu tempat (`kirimErrorService` dengan `errors.Is`/`errors.As`), 500 = log detail tapi pesan generik ke klien. Padanan Laravel: Controller=Handler, Service=Service, Store=Repository (bukan Eloquent Model, yang menggabung data dan penyimpanan). Aturan taruh kode: butuh HTTP -> handler, soal cara simpan -> store, sisanya -> service.
- **A7 middleware:** middleware = `func(next http.Handler) http.Handler` yang membungkus handler (kode sebelum `next.ServeHTTP` = request masuk, sesudahnya = response keluar), urutan rantai penting (yang pertama ditulis paling luar), `Logging` mengintip status lewat wrapper `ResponseWriter` (embedding + timpa `WriteHeader`), `Recover` = `defer` + `recover()` jadi 500 JSON, `RequestID` lewat `context.WithValue` / `r.WithContext` dan dibaca lapisan lain dari `r.Context()`, 404/405 `ServeMux` diseragamkan jadi JSON (`mux.Handler` hanya mencari; `PathValue` baru terisi di `mux.ServeHTTP`). Middleware dibuat untuk hal lintas-route yang tidak menyangkut bisnis: hampir selalu (logging, recover, request ID, timeout), tergantung kasus (auth, CORS, rate limit, body limit, kompresi, metrics). Cara membaca stack panic: cari baris pertama berawalan `/app/` (kode sendiri).
- **A8 testing:** `xxx_test.go` + `TestXxx(t *testing.T)` (bawaan, tanpa framework), `t.Errorf` (lanjut) vs `t.Fatalf` (berhenti), table-driven test dengan `t.Run`, `fakeStore` = implementasi palsu dari interface `Store` (hasil pemisahan A6), `httptest.NewRequest`/`NewRecorder` untuk uji handler tanpa server (lewat `mux.ServeHTTP` agar `PathValue` terisi), test regresi dari bug nyata (PathValue A7), `sync.WaitGroup` + `-race` untuk test concurrent, `-cover` bukan jaminan kualitas. Test dibuktikan berguna dengan merusak kode sengaja (mutation check) dan melihatnya gagal.
- **A9 postgres:** Postgres di Docker Compose (`make db`, `make psql`, `make db-reset`), driver `pgx/v5` (pin v5.8.0 karena versi baru butuh Go 1.25), `pgxpool` = pool koneksi aman untuk banyak goroutine (tidak perlu Mutex), `Query`/`QueryRow`/`Exec`, `Scan(&...)`, placeholder `$1` (cegah SQL injection), `RETURNING`, `pgx.ErrNoRows` diterjemahkan jadi `ErrNotFound` di Store, `defer rows.Close()` + `rows.Err()`, daftar kosong `[]` bukan `null`, tanpa `ORDER BY` urutan tidak terjamin. Interface `Store` berubah karena kebutuhan nyata (tambah `ctx` dan `error`; memori tidak bisa gagal, database bisa). Interface hanya dibuat saat ada banyak implementasi (Store ya; Service/Handler belum), didefinisikan di sisi pemakai, "accept interfaces, return structs". `context.Context`: sinyal batal/timeout + nilai per request, parameter pertama, dioper handler(`r.Context()`) -> service -> store -> query, jangan diputus dengan `context.Background()`, `defer cancel()`, hanya untuk function yang I/O/bisa lama. Unit test (fakeStore) vs integration test (database sungguhan, `t.Skip` bila tak ada). Server tetap hidup dan pulih sendiri saat database mati sementara (500 generik, detail di log).
- **A10 siap produksi:** konfigurasi dari environment (package `config`, fail fast, `errors.Join`), `signal.NotifyContext`, graceful shutdown (`Serve` di goroutine, channel, `select`, `srv.Shutdown` dengan context dari `Background()`), 4 timeout `http.Server`, `/healthz` vs `/readyz`, `atomic.Bool`, `main` memanggil `run()` agar `defer` jalan, `go run` tidak meneruskan sinyal `docker kill`.
- **A bonus (`a-bonus`, CRUD siap produksi):** `cmd/` + `internal/`, `/v1`, format response seragam, pagination berbatas, PUT vs PATCH (pointer), UPDATE atomik `COALESCE`, batas body + `DisallowUnknownFields`, migrasi tertanam (`go:embed`) + advisory lock, `log/slog`, timeout per request, Dockerfile multi-stage distroless, `govulncheck`. Belum ada auth/rate limit/TLS (Proyek B). Saat membuatnya Go dinaikkan 1.24 -> 1.26 (image) dan `pgx` -> v5.9.2 karena `govulncheck` menemukan celah (catatan pin v5.8.0 di A9 sudah tidak berlaku).
- **B1 auth:** bcrypt (hash satu arah, ber-salt, password tidak disimpan), JWT HS256 (bisa dibaca, tidak bisa diubah; algoritma dikunci, wajib `exp`), middleware login dipasang per route dengan `protect(h.list)` (`auth.Require(tokens)` dirakit di `main`), userID lewat context, semua query menyaring `user_id` (todo orang lain = 404), login salah = pesan sama, `json:"-"`, `JWT_SECRET` min 32 byte. Belum ada rate limit, refresh token, logout.
- **B2 query:** alur handler (ubah teks URL) -> service (aturan) -> repository (SQL) lalu hasil naik lagi, sorting pakai allowlist karena nama kolom tidak bisa lewat placeholder, `ORDER BY kolom, id` agar halaman stabil, escape `%`/`_` untuk `ILIKE`, total butuh query `count(*)` terpisah karena `LIMIT` hanya mengembalikan satu halaman (`count(*) OVER()` hilang bila halaman kosong), migrasi baru = file baru bernomor, batas `offset` besar (alternatif keyset).
- **B3 worker:** goroutine = jalur kerja bersamaan, worker = goroutine yang mengambil tugas berulang dari channel; request biasa tidak perlu pool (net/http sudah goroutine per request), pool untuk pekerjaan yang tidak perlu ditunggu user / harus dibatasi; `for range ch`, `close`, `select`+`default` (antrean penuh), `WaitGroup`, `recover` di pekerja, context sendiri (bukan `r.Context()`), shutdown berurutan HTTP -> antrean -> database. Antrean di memori hilang saat crash (tugas penting: simpan di database/Redis/broker).
- **B4 limit:** token bucket (`x/time/rate`), satu ember per IP di map + mutex, batas umum dan batas ketat login/register (`limit(h.login)`), 429 + `Retry-After`, `X-Forwarded-For` tidak dipercaya, sweeper = satu goroutine + ticker, lapisan timeout (server, request, database, job, shutdown). Mutex hanya membuat antre bagian yang dikunci (isi sesingkat mungkin); `defer` = beres-beres saat function selesai dengan cara apa pun (return atau panic), `recover` untuk menghentikan panic.
- **B5 deploy:** multi-stage + distroless (~20 MB), versi lewat `-ldflags -X`, `/api healthcheck`, compose caddy -> api -> db (hanya caddy berport), rahasia di `.env` (tidak di-commit), `restart` + `stop_grace_period`, `TRUST_PROXY` untuk IP di belakang proxy, CI GitHub Actions. Belum: server asli, backup otomatis, monitoring.

## Yang masih ragu / perlu diulang

- **Goroutine, channel, `select`, `context` (materi 10):** belum nempel kalau dipelajari sebagai daftar fitur. Dipelajari ulang lewat kasus nyata di Proyek A (A5: data race di server, A10: graceful shutdown) dan Proyek B (B3, B4). Folder `10-goroutine-channel` tetap ada sebagai bahan rujukan.

## Catatan tanya-jawab penting

- **Kenapa `flag.String` pakai `*nama`?** Ia mengembalikan alamat ("kotak") berisi nilai default. `flag.Parse()` mengisi kotak itu dari argumen, `*nama` membuka isinya. Kalau mengembalikan string biasa, kita hanya dapat salinan yang tidak ikut berubah.
- **`&x` dan `*p`:** `&x` = alamat x, `*p` = isi yang ditunjuk p. Di Go semua nilai disalin saat dioper, jadi pointer dipakai agar function bisa mengubah aslinya. Pointer `nil` yang di-deref = panic. Dibahas penuh di materi 09.
- **Named return:** `return` kosong mengembalikan variabel yang namanya ada di signature; isi dengan `=`, bukan `:=`.
- **Pola error:** gagal = `return zeroValue, err`, sukses = `return hasil, nil`.
- **`defer`:** jalan saat function akan selesai, termasuk lewat `return` lebih awal. Tidak jalan kalau `os.Exit()`.
