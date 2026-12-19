// Langkah A1: server paling kecil.
//
// Masalah: aku butuh program yang tetap hidup, menunggu request HTTP,
// lalu menjawabnya.
//
// Bandingkan dengan yang sudah kamu kenal:
//
//	NestJS  : @Controller + @Get('ping') + NestFactory.create + app.listen(8080)
//	Express : app.get('/ping', (req, res) => res.send('pong')); app.listen(8080)
//	Laravel : Route::get('/ping', fn () => 'pong');
//
// Di Go semuanya cukup dari standard library, tanpa framework.
package main

import (
	"fmt"
	"log"
	"net/http"
)

// Handler = function dengan dua parameter, selalu sama:
//
//	w : tempat MENULIS jawaban (response)
//	r : berisi permintaan yang masuk (request)
func ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong") // menulis ke body response
}

func halo(w http.ResponseWriter, r *http.Request) {
	// Membaca query string: /halo?nama=Budi
	nama := r.URL.Query().Get("nama") // "" kalau tidak ada
	if nama == "" {
		// Menulis status code. Harus dipanggil SEBELUM menulis body.
		w.WriteHeader(http.StatusBadRequest) // 400
		fmt.Fprintln(w, "parameter nama wajib diisi")
		return // jangan lupa: tanpa return, kode di bawah ikut jalan
	}
	fmt.Fprintf(w, "Halo, %s!\n", nama)
}

func main() {
	// Router: memetakan "METHOD /path" ke handler.
	// Menulis method di depan (GET) adalah fitur Go 1.22+.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", ping)
	mux.HandleFunc("GET /halo", halo)

	// ":8080" = dengarkan di semua alamat, port 8080.
	// ListenAndServe BLOCKING: baris di bawahnya hanya jalan kalau server mati.
	log.Println("server berjalan di http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err) // mencetak error lalu keluar dengan kode 1
}
