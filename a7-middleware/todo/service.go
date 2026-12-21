package todo

import (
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

func (s *Service) Daftar() []Todo {
	return s.store.Daftar()
}

func (s *Service) Detail(id int) (Todo, error) {
	t, ada := s.store.Cari(id)
	if !ada {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (s *Service) Tambah(in Input) (Todo, error) {
	in, err := validasi(in)
	if err != nil {
		return Todo{}, err
	}
	return s.store.Tambah(in), nil
}

func (s *Service) Ubah(id int, in Input) (Todo, error) {
	in, err := validasi(in)
	if err != nil {
		return Todo{}, err
	}
	t, ada := s.store.Ubah(id, in)
	if !ada {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (s *Service) Hapus(id int) error {
	if !s.store.Hapus(id) {
		return ErrNotFound
	}
	return nil
}
