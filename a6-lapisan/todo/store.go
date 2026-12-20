package todo

import (
	"slices"
	"sync"
)

// BARU: Store adalah INTERFACE (materi 07). Service hanya tahu "ada sesuatu yang
// bisa menyimpan todo", bukan bagaimana caranya. Di A9 kita tinggal membuat
// implementasi Postgres tanpa mengubah Service sama sekali.
type Store interface {
	Daftar() []Todo
	Cari(id int) (Todo, bool)
	Tambah(in Input) Todo
	Ubah(id int, in Input) (Todo, bool)
	Hapus(id int) bool
}

// MemoryStore adalah implementasi Store yang menyimpan data di memori.
// Isinya sama dengan Penyimpanan di A5, hanya dipindah ke sini.
type MemoryStore struct {
	mu        sync.Mutex
	todos     []Todo
	idBerikut int
}

// BARU: NewXxx sebagai constructor (materi 06). Mengembalikan *MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		todos: []Todo{
			{ID: 1, Judul: "Belajar net/http", Selesai: true},
			{ID: 2, Judul: "Belajar JSON", Selesai: false},
		},
		idBerikut: 3,
	}
}

func (m *MemoryStore) Daftar() []Todo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.todos)
}

func (m *MemoryStore) Cari(id int) (Todo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.todos {
		if t.ID == id {
			return t, true
		}
	}
	return Todo{}, false
}

func (m *MemoryStore) Tambah(in Input) Todo {
	m.mu.Lock()
	defer m.mu.Unlock()
	baru := Todo{ID: m.idBerikut, Judul: in.Judul, Selesai: in.Selesai}
	m.idBerikut++
	m.todos = append(m.todos, baru)
	return baru
}

func (m *MemoryStore) Ubah(id int, in Input) (Todo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.todos {
		if m.todos[i].ID == id {
			m.todos[i].Judul = in.Judul
			m.todos[i].Selesai = in.Selesai
			return m.todos[i], true
		}
	}
	return Todo{}, false
}

func (m *MemoryStore) Hapus(id int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, t := range m.todos {
		if t.ID == id {
			m.todos = slices.Delete(m.todos, i, i+1)
			return true
		}
	}
	return false
}
