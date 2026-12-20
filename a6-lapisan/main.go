// A6: kode dipisah per lapisan. main.go hanya MERAKIT bagian-bagiannya.
//
// Perbandingan:
//
//	NestJS : Controller -> Service -> Repository, dirakit otomatis oleh DI container (@Injectable)
//	Laravel: Controller -> Service -> Model/Repository, dirakit oleh service container
//	Go     : Handler -> Service -> Store, dirakit MANUAL di main (tanpa framework, tanpa magic)
package main

import (
	"log"
	"net/http"

	// BARU: import package kita sendiri. Awalannya nama module di go.mod ("belajar-golang").
	"belajar-golang/a6-lapisan/todo"
)

func main() {
	// BARU: perakitan dari dalam ke luar. Ini yang di NestJS dilakukan DI container.
	store := todo.NewMemoryStore()  // lapisan data
	svc := todo.NewService(store)   // lapisan aturan bisnis (menerima Store)
	handler := todo.NewHandler(svc) // lapisan HTTP (menerima Service)

	mux := http.NewServeMux()
	handler.Daftarkan(mux)

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
