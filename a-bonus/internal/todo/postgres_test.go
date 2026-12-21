package todo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"belajar-golang/a-bonus/internal/database"
)

// Tiap test memakai SCHEMA sendiri: terisolasi, aman dijalankan paralel dengan package lain.
func repoUji(t *testing.T) *PostgresRepository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL kosong")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("uji_%d", time.Now().UnixNano())

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	// Cleanup berjalan terbalik: schema dihapus SEBELUM pool ditutup.
	t.Cleanup(func() { pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })

	// Dua kali: migrasi harus aman diulang.
	for range 2 {
		if err := database.Migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	return NewPostgresRepository(pool)
}

func TestPostgresRepository(t *testing.T) {
	r, ctx := repoUji(t), context.Background()

	kosong, err := r.List(ctx, ListParams{Limit: 10})
	if err != nil || kosong == nil || len(kosong) != 0 {
		t.Fatalf("list kosong harus slice kosong, bukan nil: %#v, %v", kosong, err)
	}

	a, err := r.Create(ctx, "a")
	if err != nil || a.ID == 0 || a.DibuatPada.IsZero() {
		t.Fatalf("create: %+v, %v", a, err)
	}
	if _, err := r.Create(ctx, "b"); err != nil {
		t.Fatal(err)
	}

	// PATCH satu field tidak boleh mengubah field lain.
	benar := true
	got, err := r.Update(ctx, a.ID, PatchInput{Selesai: &benar})
	if err != nil || got.Judul != "a" || !got.Selesai {
		t.Fatalf("patch: %+v, %v", got, err)
	}

	selesai, err := r.List(ctx, ListParams{Limit: 10, Selesai: &benar})
	if err != nil || len(selesai) != 1 {
		t.Fatalf("filter: %+v, %v", selesai, err)
	}

	if err := r.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	for nama, err := range map[string]error{
		"get":    func() error { _, err := r.Get(ctx, a.ID); return err }(),
		"update": func() error { _, err := r.Update(ctx, a.ID, PatchInput{Selesai: &benar}); return err }(),
		"delete": r.Delete(ctx, a.ID),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, ingin ErrNotFound", nama, err)
		}
	}
}

func TestPostgresRepository_ConstraintDatabase(t *testing.T) {
	r := repoUji(t)
	// Melewati Service sengaja: database tetap menolak data rusak.
	if _, err := r.Create(context.Background(), ""); err == nil {
		t.Error("judul kosong seharusnya ditolak CHECK constraint")
	}
}
