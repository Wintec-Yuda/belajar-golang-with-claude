// A7: middleware = kode yang berlaku untuk SEMUA request (log, ID, recover, error seragam).
package main

import (
	"log"
	"net/http"

	"belajar-golang/a7-middleware/middleware"
	"belajar-golang/a7-middleware/todo"
)

func main() {
	store := todo.NewMemoryStore()
	svc := todo.NewService(store)
	handler := todo.NewHandler(svc)

	mux := http.NewServeMux()
	handler.Daftarkan(mux)

	// Hanya untuk eksperimen: handler yang sengaja panic.
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		panic("sengaja dibuat panic")
	})

	// BARU: pasang middleware. Urutan = dari luar ke dalam:
	//   RequestID -> Logging -> Recover -> (404/405 JSON) -> mux -> handler
	// RequestID paling luar agar ID sudah ada saat Logging dan Recover berjalan.
	// Recover berada di DALAM Logging, jadi hasil 500 dari panic ikut tercatat di log.
	app := middleware.Rantai(
		middleware.RapikanErrorMux(mux),
		middleware.RequestID,
		middleware.Logging,
		middleware.Recover,
	)

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app)) // BARU: yang dilayani sekarang app, bukan mux
}
