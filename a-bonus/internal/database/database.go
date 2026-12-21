// Package database: membuka pool koneksi dan menjalankan migrasi skema.
package database

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// File SQL ikut tertanam di dalam binary: deploy cukup satu file.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Angka bebas, dipakai sebagai nama kunci migrasi di Postgres.
const kunciMigrasi = 727271

func Open(ctx context.Context, url string, maxConns int) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL tidak valid: %w", err)
	}
	cfg.MaxConns = int32(maxConns) // batasi: database punya jumlah koneksi terbatas
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("membuat pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("menyambung ke database: %w", err)
	}
	return pool, nil
}

// Migrate menjalankan file migrasi yang BELUM pernah dijalankan, berurutan menurut nama,
// dalam satu transaksi. Advisory lock mencegah dua instance bermigrasi bersamaan.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi migrasi: %w", err)
	}
	defer tx.Rollback(ctx) // tidak berefek kalau sudah Commit

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, kunciMigrasi); err != nil {
		return fmt.Errorf("mengunci migrasi: %w", err)
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS bonus_schema_migrations (
		versi TEXT PRIMARY KEY, dijalankan_pada TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("tabel migrasi: %w", err)
	}

	files, err := migrations.ReadDir("migrations") // sudah terurut menurut nama
	if err != nil {
		return err
	}
	for _, f := range files {
		var sudah bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM bonus_schema_migrations WHERE versi = $1)`, f.Name(),
		).Scan(&sudah); err != nil {
			return fmt.Errorf("cek migrasi %s: %w", f.Name(), err)
		}
		if sudah {
			continue
		}
		sql, err := migrations.ReadFile("migrations/" + f.Name())
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("migrasi %s: %w", f.Name(), err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO bonus_schema_migrations (versi) VALUES ($1)`, f.Name()); err != nil {
			return fmt.Errorf("catat migrasi %s: %w", f.Name(), err)
		}
	}
	return tx.Commit(ctx)
}
