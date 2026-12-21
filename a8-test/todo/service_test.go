package todo

import (
	"errors"
	"strings"
	"testing"
)

// BARU: fakeStore = Store palsu, hidup hanya di file test. Karena Service menerima
// INTERFACE Store (A6), kita bisa menyuntikkan yang palsu tanpa mengubah satu baris pun
// kode asli. Tidak ada Mutex, tidak ada database: tes jadi cepat dan terkendali.
type fakeStore struct {
	todos           []Todo
	panggilanTambah int // BARU: mencatat berapa kali Tambah dipanggil
}

func (f *fakeStore) Daftar() []Todo { return f.todos }

func (f *fakeStore) Cari(id int) (Todo, bool) {
	for _, t := range f.todos {
		if t.ID == id {
			return t, true
		}
	}
	return Todo{}, false
}

func (f *fakeStore) Tambah(in Input) Todo {
	f.panggilanTambah++
	t := Todo{ID: len(f.todos) + 1, Judul: in.Judul, Selesai: in.Selesai}
	f.todos = append(f.todos, t)
	return t
}

func (f *fakeStore) Ubah(id int, in Input) (Todo, bool) {
	for i := range f.todos {
		if f.todos[i].ID == id {
			f.todos[i].Judul, f.todos[i].Selesai = in.Judul, in.Selesai
			return f.todos[i], true
		}
	}
	return Todo{}, false
}

func (f *fakeStore) Hapus(id int) bool {
	for i, t := range f.todos {
		if t.ID == id {
			f.todos = append(f.todos[:i], f.todos[i+1:]...)
			return true
		}
	}
	return false
}

// BARU: nama test WAJIB diawali "Test" dan menerima *testing.T.
// BARU: table-driven test: daftar kasus dalam slice, dijalankan satu per satu dengan t.Run.
// Menambah kasus = menambah satu baris, bukan menulis function baru.
func TestServiceTambah_Validasi(t *testing.T) {
	kasus := []struct {
		nama      string
		judul     string
		wantJudul string // judul yang diharapkan tersimpan
		wantPesan string // kosong = tidak boleh error
	}{
		{"normal", "Belajar Go", "Belajar Go", ""},
		{"spasi di tepi dirapikan", "  Belajar Go  ", "Belajar Go", ""},
		{"kosong", "", "", "judul wajib diisi"},
		{"hanya spasi", "   ", "", "judul wajib diisi"},
		{"tepat 100 karakter lolos", strings.Repeat("a", 100), strings.Repeat("a", 100), ""},
		{"101 karakter ditolak", strings.Repeat("a", 101), "", "judul maksimal 100 karakter"},
		// 100 huruf "é" = 100 karakter tapi 200 byte. Harus lolos: kita menghitung rune, bukan byte.
		{"100 karakter multibyte lolos", strings.Repeat("é", 100), strings.Repeat("é", 100), ""},
	}

	for _, k := range kasus {
		// BARU: t.Run membuat sub-test bernama; kegagalan menunjuk kasus yang tepat.
		t.Run(k.nama, func(t *testing.T) {
			svc := NewService(&fakeStore{})

			got, err := svc.Tambah(Input{Judul: k.judul})

			if k.wantPesan != "" {
				// BARU: errors.As memeriksa JENIS error (materi 08).
				var ev *ErrValidasi
				if !errors.As(err, &ev) {
					t.Fatalf("ingin *ErrValidasi, dapat err=%v", err)
				}
				if ev.Pesan != k.wantPesan {
					t.Errorf("pesan = %q, ingin %q", ev.Pesan, k.wantPesan)
				}
				return
			}
			if err != nil {
				t.Fatalf("tidak ingin error, dapat %v", err)
			}
			if got.Judul != k.wantJudul {
				t.Errorf("judul = %q, ingin %q", got.Judul, k.wantJudul)
			}
		})
	}
}

// Test yang memastikan sesuatu TIDAK terjadi: input salah tidak boleh menyentuh store.
func TestServiceTambah_InputSalahTidakMenyentuhStore(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	_, _ = svc.Tambah(Input{Judul: ""})

	if store.panggilanTambah != 0 {
		t.Errorf("Store.Tambah dipanggil %d kali, ingin 0", store.panggilanTambah)
	}
}

func TestServiceDetail(t *testing.T) {
	svc := NewService(&fakeStore{todos: []Todo{{ID: 1, Judul: "satu"}}})

	t.Run("ada", func(t *testing.T) {
		got, err := svc.Detail(1)
		if err != nil || got.Judul != "satu" {
			t.Errorf("got %+v, err %v", got, err)
		}
	})

	t.Run("tidak ada", func(t *testing.T) {
		_, err := svc.Detail(99)
		// BARU: errors.Is untuk error sentinel.
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("err = %v, ingin ErrNotFound", err)
		}
	})
}

func TestServiceHapus_TidakAda(t *testing.T) {
	svc := NewService(&fakeStore{})
	if err := svc.Hapus(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, ingin ErrNotFound", err)
	}
}
