// Package config: semua pengaturan dibaca dari environment, divalidasi sekali saat start.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            int
	DatabaseURL     string
	JWTSecret       string // BARU: rahasia penandatangan token; jangan pernah dicetak
	JWTTTL          time.Duration
	Workers         int  // BARU: jumlah pekerja latar belakang
	QueueSize       int  // kapasitas antrean
	RateLimit       int  // BARU: request per detik per IP
	RateBurst       int  // BARU: lonjakan yang diizinkan
	TrustProxy      bool // BARU: true HANYA kalau server di belakang proxy milik sendiri
	AuthPerMinute   int  // BARU: percobaan login/register per menit per IP
	DBMaxConns      int
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	LogLevel        slog.Level
}

func Load() (Config, error) {
	var errs []error
	c := Config{
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		Port:            angka("PORT", 8080, 1, 65535, &errs),
		DBMaxConns:      angka("DB_MAX_CONNS", 10, 1, 1000, &errs),
		RequestTimeout:  durasi("REQUEST_TIMEOUT", 5*time.Second, &errs),
		ShutdownTimeout: durasi("SHUTDOWN_TIMEOUT", 10*time.Second, &errs),
		LogLevel:        slog.LevelInfo,
		Workers:         angka("WORKERS", 3, 1, 100, &errs),
		RateLimit:       angka("RATE_LIMIT", 10, 1, 10000, &errs),
		RateBurst:       angka("RATE_BURST", 20, 1, 10000, &errs),
		TrustProxy:      os.Getenv("TRUST_PROXY") == "true",
		AuthPerMinute:   angka("AUTH_PER_MINUTE", 5, 1, 1000, &errs),
		QueueSize:       angka("QUEUE_SIZE", 100, 1, 10000, &errs),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTTTL:          durasi("JWT_TTL", time.Hour, &errs),
	}
	// BARU: secret pendek bisa ditebak; 32 byte minimum untuk HS256.
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET wajib diisi, minimal 32 byte"))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL wajib diisi"))
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		if err := c.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL %q tidak dikenal (debug|info|warn|error)", v))
		}
	}
	return c, errors.Join(errs...)
}

func angka(kunci string, bawaan, min, maks int, errs *[]error) int {
	v := os.Getenv(kunci)
	if v == "" {
		return bawaan
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > maks {
		*errs = append(*errs, fmt.Errorf("%s %q harus angka %d-%d", kunci, v, min, maks))
		return bawaan
	}
	return n
}

func durasi(kunci string, bawaan time.Duration, errs *[]error) time.Duration {
	v := os.Getenv(kunci)
	if v == "" {
		return bawaan
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		*errs = append(*errs, fmt.Errorf("%s %q tidak valid (contoh: 5s)", kunci, v))
		return bawaan
	}
	return d
}
