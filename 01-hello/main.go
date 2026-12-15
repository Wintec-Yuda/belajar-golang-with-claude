// Materi 01: dasar program Go.
//
// Tiap file Go dimulai dengan "package". Package "main" spesial:
// ia menghasilkan program yang bisa dijalankan (executable),
// dan titik masuknya adalah func main().
package main

// import: mengambil package lain. Semua dari standard library di sini.
// Go TIDAK mengizinkan import yang tidak dipakai (compile error),
// jadi tidak ada import "sisa".
import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Fungsi: tipe parameter ditulis SETELAH nama, tipe return di akhir.
// Bandingkan dengan TypeScript: function sapa(nama: string): string
//
// Nama yang diawali huruf BESAR (Sapa) = exported (public, bisa dipakai package lain).
// Huruf kecil (sapa) = private ke package. Tidak ada keyword public/private.
func sapa(nama string, bahasa string) string {
	switch bahasa {
	case "id":
		return "Halo, " + nama + "!"
	case "en":
		return "Hello, " + nama + "!"
	default:
		// fmt.Sprintf = format string, mirip printf / template string
		return fmt.Sprintf("(bahasa %q belum didukung) Hi, %s!", bahasa, nama)
	}
}

func main() {
	// Package flag: membaca argumen command line.
	// flag.String mengembalikan POINTER ke string (nanti dibahas di materi pointer),
	// makanya dipakai dengan tanda * untuk mengambil nilainya.
	nama := flag.String("nama", "Dunia", "nama yang disapa")
	bahasa := flag.String("bahasa", "id", "bahasa sapaan: id atau en")
	flag.Parse()

	// := adalah deklarasi + isi sekaligus, tipe ditebak otomatis.
	pesan := sapa(*nama, *bahasa)
	fmt.Println(pesan)

	// var: deklarasi eksplisit. Variabel tanpa nilai awal punya "zero value".
	var jumlahArgumen int
	jumlahArgumen = flag.NArg() // argumen sisa yang bukan flag
	fmt.Println("Argumen sisa:", jumlahArgumen)

	// Mengubah teks jadi huruf besar lewat package strings.
	fmt.Println(strings.ToUpper(pesan))

	// Go tidak memakai exception. Kalau ada yang salah, program
	// biasanya mengembalikan error dan kita yang memutuskan. Di sini
	// kita keluar dengan kode 1 kalau nama kosong.
	if strings.TrimSpace(*nama) == "" {
		fmt.Fprintln(os.Stderr, "nama tidak boleh kosong")
		os.Exit(1)
	}
}
