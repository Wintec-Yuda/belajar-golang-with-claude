package todo

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

// BARU: error milik lapisan service. Service TIDAK tahu HTTP, jadi ia tidak
// bicara "404" atau "400". Ia hanya bilang "tidak ditemukan" atau "input salah".
// Handler yang menerjemahkannya ke status code (materi 08).
var ErrNotFound = errors.New("todo tidak ditemukan")

// ErrValidasi adalah tipe error khusus yang membawa pesan untuk klien.
type ErrValidasi struct{ Pesan string }

func (e *ErrValidasi) Error() string { return e.Pesan }

const maksJudul = 100

// Service berisi aturan bisnis. Ia memegang Store (interface), bukan MemoryStore.
type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

// BARU: validasi dipindah dari handler ke sini, karena ini aturan bisnis,
// bukan urusan HTTP. Aturan baru (maks 100 karakter) cukup ditambah di satu tempat.
func validasi(in Input) (Input, error) {
	in.Judul = strings.TrimSpace(in.Judul)
	if in.Judul == "" {
		return in, &ErrValidasi{"judul wajib diisi"}
	}
	if utf8.RuneCountInString(in.Judul) > maksJudul {
		return in, &ErrValidasi{"judul maksimal 100 karakter"}
	}
	return in, nil
}

// BARU: setiap method menerima ctx dan meneruskannya ke Store. Service tidak lagi
// mengurus "ketemu atau tidak": Store langsung mengembalikan ErrNotFound.
func (s *Service) Daftar(ctx context.Context) ([]Todo, error) {
	return s.store.Daftar(ctx)
}

func (s *Service) Detail(ctx context.Context, id int) (Todo, error) {
	return s.store.Cari(ctx, id)
}

func (s *Service) Tambah(ctx context.Context, in Input) (Todo, error) {
	in, err := validasi(in)
	if err != nil {
		return Todo{}, err
	}
	return s.store.Tambah(ctx, in)
}

func (s *Service) Ubah(ctx context.Context, id int, in Input) (Todo, error) {
	in, err := validasi(in)
	if err != nil {
		return Todo{}, err
	}
	return s.store.Ubah(ctx, id, in)
}

func (s *Service) Hapus(ctx context.Context, id int) error {
	return s.store.Hapus(ctx, id)
}
