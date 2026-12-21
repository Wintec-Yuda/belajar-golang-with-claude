// A9: data pindah dari memori ke Postgres. Handler dan Service hampir tidak berubah.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"belajar-golang/a9-postgres/middleware"
	"belajar-golang/a9-postgres/todo"
)

func main() {
	memori := flag.Bool("memori", false, "pakai penyimpanan memori, bukan Postgres")
	flag.Parse()

	var store todo.Store // BARU: tipe interface; isinya ditentukan di bawah
	if *memori {
		log.Println("memakai MemoryStore (data hilang saat server mati)")
		store = todo.NewMemoryStore()
	} else {
		store = bukaPostgres()
	}

	svc := todo.NewService(store)
	handler := todo.NewHandler(svc)

	mux := http.NewServeMux()
	handler.Daftarkan(mux)

	app := middleware.Rantai(
		middleware.RapikanErrorMux(mux),
		middleware.RequestID,
		middleware.Logging,
		middleware.Recover,
	)

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app))
}

// bukaPostgres menyambung ke database dan menyiapkan tabel.
// (Pool tidak ditutup eksplisit; di A10 kita buat graceful shutdown yang menutupnya rapi.)
func bukaPostgres() todo.Store {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL kosong (jalankan lewat `make`, atau pakai -memori)")
	}

	// BARU: batas waktu untuk menyambung. Tanpa ini, program bisa menggantung selamanya.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// BARU: pgxpool.New hanya menyiapkan pool; koneksi sungguhan baru dicek lewat Ping.
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatalf("alamat database tidak valid: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("tidak bisa terhubung ke database (sudah `make db`?): %v", err)
	}

	pg := todo.NewPostgresStore(pool)
	if err := pg.Migrasi(ctx); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}
	log.Println("terhubung ke Postgres")
	return pg
}
