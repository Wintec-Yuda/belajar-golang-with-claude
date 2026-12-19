# A1 - Ping: server pertamamu

## Skenario

Sampai sekarang programmu jalan lalu selesai. Backend itu beda: ia **tetap hidup**, menunggu request, lalu menjawab. Langkah ini membuat server sekecil mungkin supaya kamu lihat semua bagiannya.

## Jalankan

Terminal 1 (server):

```bash
make dev p=a1-ping
```

`make dev` memakai hot reload: setiap kamu menyimpan `main.go`, server restart sendiri. Kalau hanya mau menjalankan sekali: `make serve p=a1-ping`.

Terminal 2 (anggap ini "klien"):

```bash
curl http://localhost:8080/ping
curl "http://localhost:8080/halo?nama=Budi"
curl -i "http://localhost:8080/halo"
```

Flag `-i` menampilkan status code dan header, bukan hanya body.

## Prediksi dulu (sebelum menjalankan)

Tebak jawabannya, lalu coba:

1. `curl -i http://localhost:8080/ping` : status code apa yang muncul?
2. `curl -i -X POST http://localhost:8080/ping` : status code apa? (Padahal kita tidak menulis kode untuk POST.)
3. `curl -i http://localhost:8080/tidak-ada` : status code apa? Siapa yang menjawab, kodemu atau Go?
4. `curl -i "http://localhost:8080/halo"` : kenapa statusnya 400, bukan 200?

## Yang baru di langkah ini

| Konsep | Lokasi di kode |
|---|---|
| Handler `func(w http.ResponseWriter, r *http.Request)` | `ping`, `halo` |
| Router `http.NewServeMux()` dan pola `"GET /ping"` | `main` |
| Menulis response: `fmt.Fprintln(w, ...)` | `ping` |
| Membaca query string: `r.URL.Query().Get(...)` | `halo` |
| Status code: `w.WriteHeader(...)` dan konstanta `http.StatusBadRequest` | `halo` |
| `http.ListenAndServe` bersifat blocking | `main` |
| Port Docker: `8080:8080` di `docker-compose.yml` | di luar kode |

## Dibanding yang sudah kamu tahu

| NestJS / Express / Laravel | Go |
|---|---|
| `@Get('ping')` / `app.get('/ping')` | `mux.HandleFunc("GET /ping", ping)` |
| `req.query.nama` | `r.URL.Query().Get("nama")` |
| `res.status(400).send(...)` | `w.WriteHeader(400)` lalu tulis ke `w` |
| `return` otomatis jadi response (NestJS/Laravel) | tidak ada: kamu **menulis ke `w`**, dan `return` hanya menghentikan function |
| framework menangani 404 dan 405 | `ServeMux` Go menangani keduanya sendiri |
| `app.listen(8080)` tidak memblokir kodemu | `ListenAndServe` memblokir sampai server mati |

## Rusakkan (coba sengaja bikin salah)

1. Di `halo`, hapus `return` setelah pesan 400. Panggil `/halo` tanpa nama. Apa yang tercetak, dan kenapa ada dua pesan?
2. Tukar urutannya: tulis body dulu, **baru** `w.WriteHeader(400)`. Apa status yang diterima klien? (Petunjuk: pakai `curl -i`.)
3. Ubah `":8080"` jadi `":8081"` dan simpan. Apa yang terjadi di terminal 1, dan apa yang terjadi pada `curl` ke port 8080? Kenapa port 8081 tidak bisa diakses dari Mac?
4. Hapus `"GET "` dari `"GET /ping"`. Ulangi `curl -X POST /ping`. Apa bedanya?
5. Jalankan `make serve p=a1-ping` di dua terminal sekaligus. Baca pesan errornya.

## Tugas kecil

Tambahkan endpoint `GET /waktu` yang menjawab jam server sekarang, misalnya `2026-12-19 14:30:05`. Petunjuk: `time.Now().Format("2006-01-02 15:04:05")`. Angka-angka aneh itu memang cara Go menulis format tanggal, bukan `YYYY-MM-DD`. Cari tahu kenapa di dokumentasi `time.Layout`.

## Cek paham

Jawab dengan kata sendiri (tulis di chat, nanti saya koreksi):

1. Apa isi dan fungsi parameter `w` dan `r` pada handler?
2. Kenapa `curl -X POST /ping` menjawab 405, padahal kita tidak menulis kodenya?
3. Kenapa harus `return` setelah menulis response error?
4. Kenapa `log.Fatal(err)` ada setelah `ListenAndServe`, dan kapan baris itu benar-benar jalan?

Kalau sudah, bilang saja dan kita lanjut ke A2: menampilkan daftar todo dalam JSON.
