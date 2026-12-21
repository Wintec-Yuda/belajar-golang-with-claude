# Perubahan dari A6 ke A7

Endpoint todo **tidak berubah**. Yang baru: lapisan di luar semua handler.

| Yang berubah | A6 | A7 |
|---|---|---|
| Yang dilayani server | `mux` | `app` = `mux` yang dibungkus middleware |
| Folder baru | - | `middleware/` (`middleware.go`, `errormux.go`) |
| Log | tidak ada | satu baris per request: `[id] METHOD /path -> status (durasi)` |
| ID request | tidak ada | `X-Request-ID` di response + tersimpan di `context` |
| Panic | koneksi putus tanpa jawaban | ditangkap `Recover`, klien menerima 500 JSON, stack tercatat di log |
| 404 dan 405 dari mux | teks biasa | JSON `{"error": ...}` seperti error lain |
| `kirimErrorService` | `(w, err)` | `(w, r, err)` agar log bisa memuat ID request |

Satu endpoint ditambahkan hanya untuk eksperimen: `GET /panic`.

## Urutan pembungkusan

```
request -> RequestID -> Logging -> Recover -> RapikanErrorMux -> mux -> handler
                                                                          |
response <- (balik lewat lapisan yang sama, Logging mencatat statusnya) <-+
```

Cari komentar `// BARU:` di `main.go` dan `middleware/`.
