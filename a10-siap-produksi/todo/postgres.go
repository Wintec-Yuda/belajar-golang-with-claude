package todo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// skema dijalankan saat start. "IF NOT EXISTS" membuatnya aman dijalankan berulang.
// (Proyek sungguhan memakai alat migrasi bernomor versi; ini versi paling sederhana.)
const skema = `
CREATE TABLE IF NOT EXISTS todos (
	id      SERIAL PRIMARY KEY,
	judul   TEXT    NOT NULL,
	selesai BOOLEAN NOT NULL DEFAULT false,
	dibuat  TIMESTAMPTZ NOT NULL DEFAULT now()
)`

// PostgresStore memenuhi interface Store, sama seperti MemoryStore.
// Service dan Handler tidak tahu (dan tidak peduli) yang mana yang dipakai.
type PostgresStore struct {
	// BARU: pool = kumpulan koneksi database yang dipakai ulang oleh semua request.
	// Aman dipakai banyak goroutine sekaligus, jadi TIDAK perlu Mutex seperti MemoryStore.
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// Ping memeriksa koneksi ke database (dipakai health check /readyz).
func (p *PostgresStore) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *PostgresStore) Migrasi(ctx context.Context) error {
	if _, err := p.pool.Exec(ctx, skema); err != nil {
		return fmt.Errorf("migrasi skema: %w", err)
	}
	return nil
}

func (p *PostgresStore) Daftar(ctx context.Context) ([]Todo, error) {
	// BARU: Query untuk banyak baris. $1, $2, ... = placeholder (lihat Tambah).
	rows, err := p.pool.Query(ctx, `SELECT id, judul, selesai FROM todos ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query daftar todo: %w", err)
	}
	defer rows.Close() // wajib: mengembalikan koneksi ke pool

	hasil := []Todo{} // BUKAN `var hasil []Todo`: itu nil dan jadi `null` di JSON (pelajaran A2)
	for rows.Next() {
		var t Todo
		// BARU: Scan menyalin kolom ke variabel, urutannya sama dengan SELECT. Perlu &.
		if err := rows.Scan(&t.ID, &t.Judul, &t.Selesai); err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		hasil = append(hasil, t)
	}
	// BARU: rows.Next() berhenti juga saat ada error di tengah jalan; periksa di sini.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar todo: %w", err)
	}
	return hasil, nil
}

func (p *PostgresStore) Cari(ctx context.Context, id int) (Todo, error) {
	var t Todo
	// BARU: QueryRow untuk satu baris. Error baru muncul saat Scan.
	err := p.pool.QueryRow(ctx,
		`SELECT id, judul, selesai FROM todos WHERE id = $1`, id,
	).Scan(&t.ID, &t.Judul, &t.Selesai)
	if err != nil {
		// BARU: menerjemahkan error DATABASE jadi error DOMAIN kita. Lapisan di atas
		// hanya kenal ErrNotFound, bukan pgx.ErrNoRows.
		if errors.Is(err, pgx.ErrNoRows) {
			return Todo{}, ErrNotFound
		}
		return Todo{}, fmt.Errorf("cari todo %d: %w", id, err)
	}
	return t, nil
}

func (p *PostgresStore) Tambah(ctx context.Context, in Input) (Todo, error) {
	t := Todo{Judul: in.Judul, Selesai: in.Selesai}
	// BARU: SELALU pakai placeholder ($1, $2) untuk nilai dari luar, JANGAN menyambung string.
	// Dengan placeholder, nilai dikirim terpisah dari SQL sehingga tidak bisa jadi SQL injection.
	// RETURNING: minta database mengembalikan id yang baru dibuatnya.
	err := p.pool.QueryRow(ctx,
		`INSERT INTO todos (judul, selesai) VALUES ($1, $2) RETURNING id`,
		in.Judul, in.Selesai,
	).Scan(&t.ID)
	if err != nil {
		return Todo{}, fmt.Errorf("tambah todo: %w", err)
	}
	return t, nil
}

func (p *PostgresStore) Ubah(ctx context.Context, id int, in Input) (Todo, error) {
	var t Todo
	err := p.pool.QueryRow(ctx,
		`UPDATE todos SET judul = $2, selesai = $3 WHERE id = $1
		 RETURNING id, judul, selesai`,
		id, in.Judul, in.Selesai,
	).Scan(&t.ID, &t.Judul, &t.Selesai)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Todo{}, ErrNotFound
		}
		return Todo{}, fmt.Errorf("ubah todo %d: %w", id, err)
	}
	return t, nil
}

func (p *PostgresStore) Hapus(ctx context.Context, id int) error {
	// BARU: Exec untuk perintah tanpa baris hasil. RowsAffected = berapa baris terkena.
	tag, err := p.pool.Exec(ctx, `DELETE FROM todos WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("hapus todo %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
