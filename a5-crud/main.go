// A5: CRUD lengkap (tambah PUT dan DELETE) + mengamankan data dari akses bersamaan.
//
// Perbandingan:
//
//	Node.js : satu thread, request diproses bergantian -> array biasa aman.
//	Go      : SETIAP request berjalan di goroutine sendiri, benar-benar bersamaan.
//	          Slice/variabel yang dipakai bersama WAJIB dijaga (Mutex).
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync" // BARU: Mutex
)

type Todo struct {
	ID      int    `json:"id"`
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

type TodoInput struct {
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

// BARU: semua data + kuncinya dibungkus satu struct.
// mu menjaga todos dan idBerikut: hanya satu goroutine boleh masuk sekaligus.
type Penyimpanan struct {
	mu        sync.Mutex
	todos     []Todo
	idBerikut int
}

var db = &Penyimpanan{
	todos: []Todo{
		{ID: 1, Judul: "Belajar net/http", Selesai: true},
		{ID: 2, Judul: "Belajar JSON", Selesai: false},
	},
	idBerikut: 3,
}

// BARU: pola Lock + defer Unlock. defer menjamin kunci dilepas
// di semua jalur keluar function (termasuk return awal).
func (p *Penyimpanan) Daftar() []Todo {
	// p.mu.Lock()
	// defer p.mu.Unlock()
	// BARU: kembalikan SALINAN. Kalau slice aslinya dikembalikan, handler
	// membacanya di luar kunci sementara goroutine lain append -> data race.
	return slices.Clone(p.todos)
}

func (p *Penyimpanan) Cari(id int) (Todo, bool) {
	// p.mu.Lock()
	// defer p.mu.Unlock()
	for _, t := range p.todos {
		if t.ID == id {
			return t, true
		}
	}
	return Todo{}, false
}

func (p *Penyimpanan) Tambah(in TodoInput) Todo {
	// p.mu.Lock()
	// defer p.mu.Unlock()
	baru := Todo{ID: p.idBerikut, Judul: in.Judul, Selesai: in.Selesai}
	p.idBerikut++
	p.todos = append(p.todos, baru)
	return baru
}

// BARU: Ubah mengganti isi todo yang ada. Mengubah lewat index (p.todos[i]),
// karena `for _, t := range` hanya memberi SALINAN (materi 05 dan 09).
func (p *Penyimpanan) Ubah(id int, in TodoInput) (Todo, bool) {
	// p.mu.Lock()
	// defer p.mu.Unlock()
	for i := range p.todos {
		if p.todos[i].ID == id {
			p.todos[i].Judul = in.Judul
			p.todos[i].Selesai = in.Selesai
			return p.todos[i], true
		}
	}
	return Todo{}, false
}

// BARU: Hapus membuang satu elemen dengan slices.Delete.
func (p *Penyimpanan) Hapus(id int) bool {
	// p.mu.Lock()
	// defer p.mu.Unlock()
	for i, t := range p.todos {
		if t.ID == id {
			p.todos = slices.Delete(p.todos, i, i+1)
			return true
		}
	}
	return false
}

func kirimJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("gagal menulis JSON:", err)
	}
}

func kirimError(w http.ResponseWriter, status int, pesan string) {
	kirimJSON(w, status, map[string]string{"error": pesan})
}

// BARU: dua langkah yang berulang di banyak handler dipisah jadi helper.
// Mengembalikan ok=false kalau sudah menulis error (handler cukup return).
func ambilID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		kirimError(w, http.StatusBadRequest, "id harus berupa angka")
		return 0, false
	}
	return id, true
}

func bacaInput(w http.ResponseWriter, r *http.Request) (TodoInput, bool) {
	var in TodoInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		kirimError(w, http.StatusBadRequest, "body bukan JSON yang valid")
		return in, false
	}
	in.Judul = strings.TrimSpace(in.Judul)
	if in.Judul == "" {
		kirimError(w, http.StatusBadRequest, "judul wajib diisi")
		return in, false
	}
	return in, true
}

func daftarTodo(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, db.Daftar())
}

func detailTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	t, ada := db.Cari(id)
	if !ada {
		kirimError(w, http.StatusNotFound, "todo tidak ditemukan")
		return
	}
	kirimJSON(w, http.StatusOK, t)
}

func tambahTodo(w http.ResponseWriter, r *http.Request) {
	in, ok := bacaInput(w, r)
	if !ok {
		return
	}
	baru := db.Tambah(in)
	w.Header().Set("Location", "/todos/"+strconv.Itoa(baru.ID))
	kirimJSON(w, http.StatusCreated, baru)
}

func ubahTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	in, ok := bacaInput(w, r)
	if !ok {
		return
	}
	t, ada := db.Ubah(id, in)
	if !ada {
		kirimError(w, http.StatusNotFound, "todo tidak ditemukan")
		return
	}
	kirimJSON(w, http.StatusOK, t)
}

func hapusTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilID(w, r)
	if !ok {
		return
	}
	if !db.Hapus(id) {
		kirimError(w, http.StatusNotFound, "todo tidak ditemukan")
		return
	}
	// BARU: 204 No Content = berhasil, tidak ada body. Jangan menulis body setelahnya.
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", daftarTodo)
	mux.HandleFunc("GET /todos/{id}", detailTodo)
	mux.HandleFunc("POST /todos", tambahTodo)
	mux.HandleFunc("PUT /todos/{id}", ubahTodo)     // BARU
	mux.HandleFunc("DELETE /todos/{id}", hapusTodo) // BARU

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
