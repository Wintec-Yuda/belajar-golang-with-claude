package todo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"belajar-golang/b1-auth/internal/database"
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

func buatUser(t *testing.T, r *PostgresRepository, email string) int64 {
	t.Helper()
	var id int64
	if err := r.pool.QueryRow(context.Background(),
		`INSERT INTO b1_users (email, password_hash) VALUES ($1, 'x') RETURNING id`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Test terpenting di B1: user lain tidak bisa melihat, mengubah, atau menghapus todo-ku.
func TestPostgresRepository_TerpisahPerUser(t *testing.T) {
	r, ctx := repoUji(t), context.Background()
	budi, ani := buatUser(t, r, "budi@x.com"), buatUser(t, r, "ani@x.com")

	punyaBudi, err := r.Create(ctx, budi, "rahasia budi")
	if err != nil {
		t.Fatal(err)
	}

	daftarAni, err := r.List(ctx, ani, ListParams{Limit: 10})
	if err != nil || daftarAni == nil || len(daftarAni) != 0 {
		t.Fatalf("Ani harus melihat daftar kosong: %#v, %v", daftarAni, err)
	}
	benar := true
	_, errGet := r.Get(ctx, ani, punyaBudi.ID)
	_, errUpdate := r.Update(ctx, ani, punyaBudi.ID, PatchInput{Selesai: &benar})
	for nama, err := range map[string]error{"get": errGet, "update": errUpdate, "delete": r.Delete(ctx, ani, punyaBudi.ID)} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s oleh Ani: %v, ingin ErrNotFound", nama, err)
		}
	}

	utuh, err := r.Get(ctx, budi, punyaBudi.ID)
	if err != nil || utuh.Selesai {
		t.Fatalf("todo Budi berubah: %+v, %v", utuh, err)
	}
}

// PATCH satu field tidak mengubah field lain, dan filter bekerja.
func TestPostgresRepository_PatchDanFilter(t *testing.T) {
	r, ctx := repoUji(t), context.Background()
	u := buatUser(t, r, "a@x.com")
	a, err := r.Create(ctx, u, "a")
	if err != nil {
		t.Fatal(err)
	}
	benar := true
	got, err := r.Update(ctx, u, a.ID, PatchInput{Selesai: &benar})
	if err != nil || got.Judul != "a" || !got.Selesai {
		t.Fatalf("patch: %+v, %v", got, err)
	}
	selesai, err := r.List(ctx, u, ListParams{Limit: 10, Selesai: &benar})
	if err != nil || len(selesai) != 1 {
		t.Fatalf("filter: %+v, %v", selesai, err)
	}
	if err := r.Delete(ctx, u, a.ID); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresRepository_ConstraintDatabase(t *testing.T) {
	r := repoUji(t)
	u := buatUser(t, r, "a@x.com")
	if _, err := r.Create(context.Background(), u, ""); err == nil {
		t.Error("judul kosong seharusnya ditolak CHECK constraint")
	}
}
