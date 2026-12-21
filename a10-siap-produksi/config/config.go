// Package config membaca pengaturan aplikasi dari environment variable.
//
// Prinsip (12-factor): pengaturan yang berbeda antar lingkungan (laptop, staging, produksi)
// TIDAK ditulis di kode, tapi dibaca dari luar. Kode yang sama, pengaturan berbeda.
//
//	NestJS : ConfigModule + process.env
//	Laravel: .env + config()
//	Go     : os.Getenv, dibungkus satu tempat agar rapi dan teruji
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	Store           string // "postgres" atau "memory"
	DatabaseURL     string
	ShutdownTimeout time.Duration
}

// Load membaca semua pengaturan dan memeriksanya sekaligus.
// Prinsip "fail fast": lebih baik program menolak start dengan pesan jelas
// daripada jalan setengah-setengah lalu rusak saat ada request.
func Load() (Config, error) {
	c := Config{
		// BARU: nilai bawaan (default) untuk yang tidak wajib.
		Port:            ambil("PORT", "8080"),
		Store:           ambil("STORE", "postgres"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ShutdownTimeout: 10 * time.Second,
	}

	// BARU: kumpulkan SEMUA masalah dulu, laporkan sekaligus (errors.Join, materi 08),
	// jadi pengguna tidak perlu memperbaiki satu-satu sambil menjalankan ulang berkali-kali.
	var masalah []error

	if n, err := strconv.Atoi(c.Port); err != nil || n < 1 || n > 65535 {
		masalah = append(masalah, fmt.Errorf("PORT %q bukan nomor port yang valid (1-65535)", c.Port))
	}

	switch c.Store {
	case "postgres":
		if c.DatabaseURL == "" {
			masalah = append(masalah, errors.New("DATABASE_URL wajib diisi untuk STORE=postgres"))
		}
	case "memory":
	default:
		masalah = append(masalah, fmt.Errorf("STORE %q tidak dikenal (pilih: postgres, memory)", c.Store))
	}

	if v := os.Getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v) // contoh nilai: 500ms, 10s, 1m
		if err != nil || d <= 0 {
			masalah = append(masalah, fmt.Errorf("SHUTDOWN_TIMEOUT %q tidak valid (contoh: 10s)", v))
		} else {
			c.ShutdownTimeout = d
		}
	}

	return c, errors.Join(masalah...) // Join dari slice kosong menghasilkan nil
}

func ambil(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}
