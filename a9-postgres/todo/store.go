package todo

import (
	"context"
	"slices"
	"sync"
)

// BARU: interface Store BERUBAH dari A6/A8. Dua hal yang tadinya tidak perlu sekarang wajib:
//
//  1. context.Context di parameter pertama. Query database harus bisa DIBATALKAN
//     (klien memutus koneksi, atau waktu habis). Konvensi Go: ctx selalu parameter pertama.
//  2. error di return. Memori tidak pernah gagal; database bisa (koneksi putus, query salah).
//     Untuk "tidak ketemu" kini dipakai ErrNotFound, bukan bool.
//
// Pelajaran: interface dirancang dari kebutuhan. Saat kebutuhan nyata muncul (database),
// interface ikut disesuaikan. Karena lapisannya terpisah, perubahannya terkendali:
// kompilator menunjuk semua tempat yang harus ikut berubah.
type Store interface {
	Daftar(ctx context.Context) ([]Todo, error)
	Cari(ctx context.Context, id int) (Todo, error) // ErrNotFound jika tidak ada
	Tambah(ctx context.Context, in Input) (Todo, error)
	Ubah(ctx context.Context, id int, in Input) (Todo, error) // ErrNotFound jika tidak ada
	Hapus(ctx context.Context, id int) error                  // ErrNotFound jika tidak ada
}

// MemoryStore tetap ada: berguna untuk eksperimen cepat tanpa database (flag -memori).
// Ia mengabaikan ctx (tidak ada yang perlu dibatalkan di memori).
type MemoryStore struct {
	mu        sync.Mutex
	todos     []Todo
	idBerikut int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		todos: []Todo{
			{ID: 1, Judul: "Belajar net/http", Selesai: true},
			{ID: 2, Judul: "Belajar JSON", Selesai: false},
		},
		idBerikut: 3,
	}
}

func (m *MemoryStore) Daftar(_ context.Context) ([]Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.todos), nil
}

func (m *MemoryStore) Cari(_ context.Context, id int) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.todos {
		if t.ID == id {
			return t, nil
		}
	}
	return Todo{}, ErrNotFound
}

func (m *MemoryStore) Tambah(_ context.Context, in Input) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	baru := Todo{ID: m.idBerikut, Judul: in.Judul, Selesai: in.Selesai}
	m.idBerikut++
	m.todos = append(m.todos, baru)
	return baru, nil
}

func (m *MemoryStore) Ubah(_ context.Context, id int, in Input) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.todos {
		if m.todos[i].ID == id {
			m.todos[i].Judul = in.Judul
			m.todos[i].Selesai = in.Selesai
			return m.todos[i], nil
		}
	}
	return Todo{}, ErrNotFound
}

func (m *MemoryStore) Hapus(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, t := range m.todos {
		if t.ID == id {
			m.todos = slices.Delete(m.todos, i, i+1)
			return nil
		}
	}
	return ErrNotFound
}
