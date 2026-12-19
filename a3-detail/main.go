// A3: detail satu todo lewat GET /todos/{id}.
//
// Perbandingan:
//
//	NestJS  : @Get(':id') detail(@Param('id') id)   (+ ParseIntPipe, NotFoundException)
//	Express : app.get('/todos/:id', (req,res) => req.params.id)
//	Laravel : Route::get('/todos/{id}') + findOrFail
//	Go      : pola "/todos/{id}" + r.PathValue("id"), konversi dan 404 kita tulis sendiri
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv" // BARU: konversi string <-> angka
)

type Todo struct {
	ID      int    `json:"id"`
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

var todos = []Todo{
	{ID: 1, Judul: "Belajar net/http", Selesai: true},
	{ID: 2, Judul: "Belajar JSON", Selesai: false},
	{ID: 3, Judul: "Bikin endpoint tambah todo", Selesai: false},
}

// BARU: helper agar tidak mengulang 3 baris yang sama di tiap handler.
// Urutannya wajib: header -> status -> body.
func kirimJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("gagal menulis JSON:", err)
	}
}

// BARU: error juga dikirim sebagai JSON, supaya klien API bisa membacanya konsisten.
func kirimError(w http.ResponseWriter, status int, pesan string) {
	kirimJSON(w, status, map[string]string{"error": pesan})
}

func daftarTodo(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, todos)
}

func detailTodo(w http.ResponseWriter, r *http.Request) {
	// BARU: PathValue mengambil bagian {id} dari URL. Hasilnya SELALU string.
	idStr := r.PathValue("id")

	// BARU: Atoi (ASCII to int) mengembalikan (int, error). "abc" -> error.
	id, err := strconv.Atoi(idStr)
	if err != nil {
		kirimError(w, http.StatusBadRequest, "id harus berupa angka")
		return
	}

	// BARU: cari di slice. Tidak ketemu = 404 buatan kita (bukan dari ServeMux).
	for _, t := range todos {
		if t.ID == id {
			kirimJSON(w, http.StatusOK, t)
			return
		}
	}
	kirimError(w, http.StatusNotFound, "todo tidak ditemukan")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", daftarTodo)
	mux.HandleFunc("GET /todos/{id}", detailTodo) // BARU: {id} = wildcard path

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
