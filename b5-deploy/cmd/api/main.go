// Command api: titik masuk aplikasi. Isinya hanya merakit bagian-bagian.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"

	"belajar-golang/b5-deploy/internal/auth"
	"belajar-golang/b5-deploy/internal/config"
	"belajar-golang/b5-deploy/internal/database"
	"belajar-golang/b5-deploy/internal/email"
	"belajar-golang/b5-deploy/internal/httpx"
	"belajar-golang/b5-deploy/internal/ratelimit"
	"belajar-golang/b5-deploy/internal/todo"
	"belajar-golang/b5-deploy/internal/worker"
)

// Diisi saat build lewat -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// BARU: mode healthcheck, dipakai Docker.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		port := cmp.Or(os.Getenv("PORT"), "8080")
		if err := healthcheck("http://127.0.0.1:" + port + "/readyz"); err != nil {
			slog.Error("healthcheck gagal", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("aplikasi berhenti", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("konfigurasi: %w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)
	log.Info("mulai", "version", version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pool, err := database.Open(startCtx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(startCtx, pool); err != nil {
		return err
	}

	var ready atomic.Bool
	ready.Store(true)

	mux := http.NewServeMux()
	// BARU: rakit bagian auth, lalu berikan middleware loginnya ke route todo.
	tokens := auth.NewTokens(cfg.JWTSecret, cfg.JWTTTL)
	// BARU: pekerja latar belakang untuk tugas yang tidak perlu ditunggu user.
	jobs := worker.New(cfg.Workers, cfg.QueueSize, 10*time.Second, log)
	mailer := email.NewWelcome(jobs, email.LogSender{Delay: 3 * time.Second}, log)
	authSvc, err := auth.NewService(auth.NewPostgresRepository(pool), bcrypt.DefaultCost, mailer)
	if err != nil {
		return err
	}
	// BARU: dua pembatas. Umum untuk semua request, ketat untuk login/register.
	umum := ratelimit.New(rate.Limit(cfg.RateLimit), cfg.RateBurst)
	ketat := ratelimit.New(rate.Every(time.Minute/time.Duration(cfg.AuthPerMinute)), cfg.AuthPerMinute)
	umum.PercayaProxy, ketat.PercayaProxy = cfg.TrustProxy, cfg.TrustProxy
	go umum.Sweep(ctx, time.Minute, 10*time.Minute)
	go ketat.Sweep(ctx, time.Minute, 10*time.Minute)

	auth.NewHandler(authSvc, tokens, log).Register(mux, ketat.Route)
	todo.NewHandler(todo.NewService(todo.NewPostgresRepository(pool)), log).Register(mux, auth.Require(tokens))
	httpx.Health(mux, pool, &ready)

	srv := &http.Server{
		Handler: httpx.Chain(httpx.Router(mux),
			httpx.RequestID,
			httpx.Logging(log),
			httpx.Recover(log),
			httpx.SecurityHeaders,
			umum.Middleware, // BARU: setelah Logging, agar request yang ditolak tetap tercatat
			httpx.Timeout(cfg.RequestTimeout),
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.RequestTimeout + 5*time.Second, // harus lebih longgar dari batas request
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return fmt.Errorf("membuka port %d: %w", cfg.Port, err)
	}
	log.Info("server berjalan", "port", cfg.Port)

	err = httpx.Serve(ctx, srv, ln, cfg.ShutdownTimeout, func() {
		ready.Store(false)
		log.Info("sinyal berhenti diterima, menyelesaikan request aktif")
	})
	// BARU: urutan penting. HTTP sudah berhenti (tidak ada tugas baru), sekarang
	// habiskan antrean. Database ditutup paling akhir oleh defer pool.Close().
	log.Info("menunggu tugas latar belakang selesai")
	drainCtx, drainCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer drainCancel()
	if derr := jobs.Shutdown(drainCtx); derr != nil {
		log.Error("antrean tidak habis tepat waktu", "error", derr)
	}
	log.Info("server berhenti")
	return err
}
