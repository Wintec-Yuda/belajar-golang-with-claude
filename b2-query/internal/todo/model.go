package todo

import (
	"errors"
	"time"
)

type Todo struct {
	ID         int64     `json:"id"`
	Judul      string    `json:"judul"`
	Selesai    bool      `json:"selesai"`
	DibuatPada time.Time `json:"dibuat_pada"`
	DiubahPada time.Time `json:"diubah_pada"`
}

type CreateInput struct {
	Judul string `json:"judul"`
}

// Pointer membedakan "tidak dikirim" (nil) dari "dikirim dengan nilai kosong/false".
type ReplaceInput struct { // PUT: semua field wajib
	Judul   *string `json:"judul"`
	Selesai *bool   `json:"selesai"`
}

type PatchInput struct { // PATCH: hanya yang dikirim yang berubah
	Judul   *string `json:"judul"`
	Selesai *bool   `json:"selesai"`
}

type ListParams struct {
	Limit   int
	Offset  int
	Selesai *bool // nil = semua

	// BARU
	Q    string // cari di judul; kosong = tanpa pencarian
	Sort string // nama kolom urutan, sudah diperiksa Service
	Desc bool   // true = urutan menurun
}

var ErrNotFound = errors.New("todo tidak ditemukan")

// ValidationError membawa pesan per field untuk klien.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "input tidak valid" }
