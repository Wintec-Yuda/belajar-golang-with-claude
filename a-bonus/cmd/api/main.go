// Command api: titik masuk aplikasi. Isinya hanya merakit bagian-bagian.
package main

import (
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

	"belajar-golang/a-bonus/internal/config"
	"belajar-golang/a-bonus/internal/database"
	"belajar-golang/a-bonus/internal/httpx"
	"belajar-golang/a-bonus/internal/todo"
)

func main() {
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
	todo.NewHandler(todo.NewService(todo.NewPostgresRepository(pool)), log).Register(mux)
	httpx.Health(mux, pool, &ready)

	srv := &http.Server{
		Handler: httpx.Chain(httpx.Router(mux),
			httpx.RequestID,
			httpx.Logging(log),
			httpx.Recover(log),
			httpx.SecurityHeaders,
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
	log.Info("server berhenti")
	return err
}
