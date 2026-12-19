// A2: daftar todo dalam JSON.
//
// Perbandingan:
//
//	NestJS/Express : res.json(todos)  -> object JS otomatis jadi JSON
//	Laravel        : return response()->json($todos)
//	Go             : json.NewEncoder(w).Encode(todos) -> kita yang set header dan encode
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// BARU: struct dengan tag `json:"..."`. Tag menentukan nama field di JSON.
// Tanpa tag, JSON memakai nama Go apa adanya ("ID", "Judul", ...).
// Hanya field berawalan HURUF BESAR yang ikut di-encode (exported).
type Todo struct {
	ID      int    `json:"id"`
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

// BARU: data sementara di memori (slice). Belum ada database.
var todos = []Todo{
	{ID: 1, Judul: "Belajar net/http", Selesai: true},
	{ID: 2, Judul: "Belajar JSON", Selesai: false},
	{ID: 3, Judul: "Bikin endpoint tambah todo", Selesai: false},
}

func daftarTodo(w http.ResponseWriter, r *http.Request) {
	// BARU: beri tahu klien bahwa isinya JSON. Wajib dipasang SEBELUM menulis body,
	// karena header terkirim bersama tulisan pertama (ingat pelajaran A1).
	w.Header().Set("Content-Type", "application/json")

	// BARU: Encode mengubah slice Go jadi JSON dan langsung menulisnya ke w.
	// Encode mengembalikan error (misalnya klien memutus koneksi).
	if err := json.NewEncoder(w).Encode(todos); err != nil {
		log.Println("gagal menulis JSON:", err)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", daftarTodo)

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
