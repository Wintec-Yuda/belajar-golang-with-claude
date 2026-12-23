package todo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"belajar-golang/b5-deploy/internal/database"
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
		`INSERT INTO b5_users (email, password_hash) VALUES ($1, 'x') RETURNING id`, email).Scan(&id); err != nil {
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

	daftarAni, _, err := r.List(ctx, ani, ListParams{Limit: 10, Sort: "id", Q: "rahasia"})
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
	selesai, _, err := r.List(ctx, u, ListParams{Limit: 10, Sort: "id", Selesai: &benar})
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

func TestPostgresRepository_CariUrutHalaman(t *testing.T) {
	r, ctx := repoUji(t), context.Background()
	u := buatUser(t, r, "a@x.com")
	for _, judul := range []string{"Belajar Go", "belajar SQL", "Diskon 50% hari ini", "Diskon 500 ribu"} {
		if _, err := r.Create(ctx, u, judul); err != nil {
			t.Fatal(err)
		}
	}

	kasus := []struct {
		nama  string
		p     ListParams
		total int64
		want  string
	}{
		{"cari abaikan huruf besar", ListParams{Q: "BELAJAR", Sort: "id"}, 2, "Belajar Go|belajar SQL"},
		{"persen dicari apa adanya", ListParams{Q: "50%", Sort: "id"}, 1, "Diskon 50% hari ini"},
		{"garis bawah bukan wildcard", ListParams{Q: "_", Sort: "id"}, 0, ""},
		{"urut id menurun", ListParams{Sort: "id", Desc: true, Limit: 2}, 4, "Diskon 500 ribu|Diskon 50% hari ini"},
		{"halaman kedua", ListParams{Sort: "id", Limit: 2, Offset: 2}, 4, "Diskon 50% hari ini|Diskon 500 ribu"},
		{"melewati akhir, total tetap", ListParams{Sort: "id", Offset: 99}, 4, ""},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if k.p.Limit == 0 {
				k.p.Limit = 10
			}
			items, total, err := r.List(ctx, u, k.p)
			if err != nil {
				t.Fatal(err)
			}
			judul := make([]string, len(items))
			for i, it := range items {
				judul[i] = it.Judul
			}
			if got := strings.Join(judul, "|"); got != k.want || total != k.total {
				t.Errorf("got %q total %d, ingin %q total %d", got, total, k.want, k.total)
			}
		})
	}

	// Semua kolom yang diizinkan Service harus dikenal repository.
	for kolom := range kolomUrut {
		if _, _, err := r.List(ctx, u, ListParams{Sort: kolom, Limit: 1}); err != nil {
			t.Errorf("sort %s: %v", kolom, err)
		}
	}
}

// Timeout bekerja sampai ke database: context habis = query dibatalkan, tidak ditunggu.
func TestPostgresRepository_TimeoutMembatalkanQuery(t *testing.T) {
	r := repoUji(t)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	mulai := time.Now()
	_, err := r.pool.Exec(ctx, `SELECT pg_sleep(10)`)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(mulai) > 3*time.Second {
		t.Errorf("err = %v, lama = %v", err, time.Since(mulai))
	}
}
