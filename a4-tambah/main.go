// A4: tambah todo lewat POST /todos (membaca JSON dari body request).
//
// Perbandingan:
//
//	NestJS  : @Post() tambah(@Body() dto: CreateTodoDto)  (+ ValidationPipe)
//	Express : app.post('/todos', (req,res) => req.body)   (+ express.json())
//	Laravel : $request->validate([...]); Todo::create(...)
//	Go      : json.NewDecoder(r.Body).Decode(&input), validasi kita tulis sendiri
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings" // BARU: TrimSpace untuk validasi
)

type Todo struct {
	ID      int    `json:"id"`
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

// BARU: struct khusus untuk data MASUK. Klien hanya boleh mengirim judul;
// id dan selesai bukan urusan klien. Mirip DTO di NestJS.
type TambahTodoInput struct {
	Judul string `json:"judul"`
}

var todos = []Todo{
	{ID: 1, Judul: "Belajar net/http", Selesai: true},
	{ID: 2, Judul: "Belajar JSON", Selesai: false},
}

// BARU: penghitung id berikutnya (pengganti auto-increment database).
var idBerikut = 3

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

func daftarTodo(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, todos)
}

func detailTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		kirimError(w, http.StatusBadRequest, "id harus berupa angka")
		return
	}
	for _, t := range todos {
		if t.ID == id {
			kirimJSON(w, http.StatusOK, t)
			return
		}
	}
	kirimError(w, http.StatusNotFound, "todo tidak ditemukan")
}

func tambahTodo(w http.ResponseWriter, r *http.Request) {
	// BARU: baca body request. Decode(&input) mengisi input dari JSON.
	// Perhatikan &: Decode perlu ALAMAT supaya bisa mengubah isi variabel (materi pointer).
	var input TambahTodoInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		kirimError(w, http.StatusBadRequest, "body bukan JSON yang valid")
		return
	}

	// BARU: validasi manual. Go tidak punya validator bawaan seperti class-validator.
	input.Judul = strings.TrimSpace(input.Judul)
	if input.Judul == "" {
		kirimError(w, http.StatusBadRequest, "judul wajib diisi")
		return
	}

	// BARU: id dibuat server, selesai selalu mulai dari false.
	baru := Todo{ID: idBerikut, Judul: input.Judul, Selesai: false}
	idBerikut++
	todos = append(todos, baru) // ingat: hasil append wajib ditampung

	// BARU: 201 Created (bukan 200) + header Location menunjuk ke sumber baru.
	w.Header().Set("Location", "/todos/"+strconv.Itoa(baru.ID))
	kirimJSON(w, http.StatusCreated, baru)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", daftarTodo)
	mux.HandleFunc("GET /todos/{id}", detailTodo)
	mux.HandleFunc("POST /todos", tambahTodo) // BARU

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
