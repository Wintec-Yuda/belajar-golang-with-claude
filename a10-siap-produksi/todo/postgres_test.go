package todo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// BARU: INTEGRATION TEST. Berbeda dengan unit test (fakeStore, cepat, tanpa dunia luar),
// test ini memakai Postgres SUNGGUHAN, karena yang diuji justru SQL-nya.
// Jika TEST_DATABASE_URL tidak ada, test dilewati (t.Skip), bukan gagal.
// Memakai database TERPISAH (belajar_test) agar data aplikasi tidak terhapus.
func storePG(t *testing.T) *PostgresStore {
	t.Helper() // BARU: kegagalan di dalam helper ditunjukkan di baris pemanggilnya
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL kosong; lewati integration test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	s := NewPostgresStore(pool)
	if err := s.Migrasi(ctx); err != nil {
		t.Fatalf("migrasi: %v (sudah `make db`?)", err)
	}
	// Mulai dari tabel kosong dan id mulai dari 1 di setiap test.
	if _, err := pool.Exec(ctx, `TRUNCATE todos RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPostgres_AlurLengkap(t *testing.T) {
	s, ctx := storePG(t), context.Background()

	baru, err := s.Tambah(ctx, Input{Judul: "satu"})
	if err != nil || baru.ID != 1 {
		t.Fatalf("Tambah: %+v, %v", baru, err)
	}

	got, err := s.Cari(ctx, baru.ID)
	if err != nil || got.Judul != "satu" || got.Selesai {
		t.Fatalf("Cari: %+v, %v", got, err)
	}

	diubah, err := s.Ubah(ctx, 1, Input{Judul: "satu (ubah)", Selesai: true})
	if err != nil || diubah.Judul != "satu (ubah)" || !diubah.Selesai {
		t.Fatalf("Ubah: %+v, %v", diubah, err)
	}

	if err := s.Hapus(ctx, 1); err != nil {
		t.Fatalf("Hapus: %v", err)
	}
	if _, err := s.Cari(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Cari setelah hapus: err = %v, ingin ErrNotFound", err)
	}
}

func TestPostgres_TidakAdaJadiErrNotFound(t *testing.T) {
	s, ctx := storePG(t), context.Background()

	if _, err := s.Cari(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Cari: %v", err)
	}
	if _, err := s.Ubah(ctx, 99, Input{Judul: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Ubah: %v", err)
	}
	if err := s.Hapus(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Hapus: %v", err)
	}
}

// Pelajaran A2 kembali: daftar kosong harus berupa [] bukan null.
func TestPostgres_DaftarKosongBukanNull(t *testing.T) {
	s := storePG(t)

	daftar, err := s.Daftar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(daftar)
	if string(b) != "[]" {
		t.Errorf("JSON = %s, ingin []", b)
	}
}

// BARU: bukti placeholder aman. Teks berbahaya diperlakukan sebagai DATA biasa,
// bukan sebagai SQL: tabel tidak terhapus, dan teksnya tersimpan apa adanya.
func TestPostgres_SQLInjectionTidakBerhasil(t *testing.T) {
	s, ctx := storePG(t), context.Background()
	jahat := `x'); DROP TABLE todos; --`

	baru, err := s.Tambah(ctx, Input{Judul: jahat})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Cari(ctx, baru.ID)
	if err != nil || got.Judul != jahat {
		t.Errorf("judul tersimpan = %q, err = %v", got.Judul, err)
	}
}

func TestPostgres_ContextDibatalkan(t *testing.T) {
	s := storePG(t)
	ctx, batal := context.WithCancel(context.Background())
	batal() // dibatalkan sebelum query dimulai

	if _, err := s.Daftar(ctx); err == nil {
		t.Error("ingin error karena context dibatalkan, dapat nil")
	}
}
