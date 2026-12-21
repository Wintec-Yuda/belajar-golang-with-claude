// A10: siap dijalankan sungguhan: konfigurasi dari environment, timeout server,
// health check, dan graceful shutdown.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"belajar-golang/a10-siap-produksi/config"
	"belajar-golang/a10-siap-produksi/middleware"
	"belajar-golang/a10-siap-produksi/todo"
)

// BARU: main HANYA memanggil run() lalu keluar. Alasannya: log.Fatal memanggil os.Exit
// yang MELEWATI semua `defer`. Dengan run() mengembalikan error, semua defer di dalamnya
// (stop sinyal, tutup pool database) pasti sempat berjalan.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("konfigurasi tidak valid:\n%w", err)
	}
	// Jangan mencetak DatabaseURL: isinya berisi password.
	log.Printf("konfigurasi: port=%s store=%s shutdown_timeout=%s", cfg.Port, cfg.Store, cfg.ShutdownTimeout)

	// BARU: signal.NotifyContext mengubah sinyal OS (Ctrl+C = SIGINT, `docker stop` = SIGTERM)
	// menjadi context yang dibatalkan saat sinyal itu datang. Jembatan dari dunia OS ke context.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, tutup, err := bukaStore(ctx, cfg)
	if err != nil {
		return err
	}
	defer tutup() // sekarang PASTI dijalankan saat shutdown, tidak lagi terlewat

	handler := todo.NewHandler(todo.NewService(store))
	mux := http.NewServeMux()
	handler.Daftarkan(mux)

	var siap atomic.Bool
	siap.Store(true)
	daftarkanHealth(mux, store, &siap)
	mux.HandleFunc("GET /lambat", lambat) // hanya untuk eksperimen shutdown

	app := middleware.Rantai(
		middleware.RapikanErrorMux(mux),
		middleware.RequestID,
		middleware.Logging,
		middleware.Recover,
	)

	// BARU: http.Server eksplisit dengan timeout. http.ListenAndServe(...) yang kita pakai
	// sebelumnya TIDAK punya timeout: koneksi lambat/nakal bisa menahan server selamanya
	// (serangan "slowloris").
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,  // batas menerima header request
		ReadTimeout:       10 * time.Second, // batas menerima seluruh request
		WriteTimeout:      15 * time.Second, // batas menulis response
		IdleTimeout:       60 * time.Second, // batas koneksi menganggur
	}

	// Membuka port di sini (bukan di dalam Serve) agar kegagalan (port dipakai) langsung terlihat.
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("tidak bisa membuka port %s: %w", cfg.Port, err)
	}

	log.Printf("server berjalan di http://localhost:%s (Ctrl+C untuk berhenti)", cfg.Port)
	return serve(ctx, srv, ln, cfg.ShutdownTimeout, func() { siap.Store(false) })
}

// bukaStore memilih Store sesuai konfigurasi, dan mengembalikan fungsi untuk menutupnya.
func bukaStore(ctx context.Context, cfg config.Config) (todo.Store, func(), error) {
	if cfg.Store == "memory" {
		log.Println("memakai MemoryStore (data hilang saat server mati)")
		return todo.NewMemoryStore(), func() {}, nil
	}

	konek, batal := context.WithTimeout(ctx, 10*time.Second)
	defer batal()

	pool, err := pgxpool.New(konek, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("alamat database tidak valid: %w", err)
	}
	if err := pool.Ping(konek); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("tidak bisa terhubung ke database (sudah `make db`?): %w", err)
	}
	pg := todo.NewPostgresStore(pool)
	if err := pg.Migrasi(konek); err != nil {
		pool.Close()
		return nil, nil, err
	}
	log.Println("terhubung ke Postgres")
	return pg, pool.Close, nil
}

// lambat sengaja memakan 5 detik. Dipakai untuk melihat graceful shutdown:
// kirim request ini, lalu tekan Ctrl+C di server SELAMA 5 detik itu.
func lambat(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(5 * time.Second):
		fmt.Fprintln(w, "selesai setelah 5 detik")
	case <-r.Context().Done():
		// Terjadi kalau KLIEN memutus koneksi (atau server dipaksa Close).
		// Perhatikan: Shutdown yang sopan TIDAK membatalkan context ini.
		log.Println("/lambat: request dibatalkan")
	}
}
