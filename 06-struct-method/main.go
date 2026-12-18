// Materi 06: struct dan method.
//
// Go tidak punya class. Gantinya:
//   - struct : kumpulan field (data)
//   - method : function yang "menempel" pada sebuah tipe
//   - embedding : pengganti pewarisan (composition over inheritance)
package main

import (
	"errors"
	"fmt"
)

// Definisi struct. Huruf besar di nama field = exported (bisa diakses package lain).
// Tag di dalam `...` dipakai package lain, misalnya encoding/json (materi 13).
type Produk struct {
	ID    int     `json:"id"`
	Nama  string  `json:"nama"`
	Harga float64 `json:"harga"`
	Stok  int     `json:"stok"`
}

// Constructor: Go tidak punya keyword "constructor". Konvensinya sebuah
// function bernama NewXxx yang mengembalikan struct (atau pointer) + error.
func NewProduk(id int, nama string, harga float64) (*Produk, error) {
	if nama == "" {
		return nil, errors.New("nama produk tidak boleh kosong")
	}
	if harga <= 0 {
		return nil, fmt.Errorf("harga harus positif, dapat %.0f", harga)
	}
	return &Produk{ID: id, Nama: nama, Harga: harga}, nil
}

// Method dengan VALUE receiver: (p Produk) bekerja pada SALINAN.
// Cocok untuk method yang hanya membaca.
func (p Produk) Label() string {
	return fmt.Sprintf("%s (Rp%.0f, stok %d)", p.Nama, p.Harga, p.Stok)
}

// Method dengan POINTER receiver: (p *Produk) bekerja pada ASLINYA.
// Wajib dipakai kalau method mengubah isi struct.
func (p *Produk) Kurangi(n int) error {
	if n > p.Stok {
		return fmt.Errorf("stok %s tidak cukup: sisa %d, diminta %d", p.Nama, p.Stok, n)
	}
	p.Stok -= n
	return nil
}

// Contoh salah: value receiver mengubah salinan, aslinya tidak berubah.
func (p Produk) NaikkanHargaSalah(persen float64) {
	p.Harga = p.Harga * (1 + persen/100)
}

func (p *Produk) NaikkanHarga(persen float64) {
	p.Harga = p.Harga * (1 + persen/100)
}

// String() membuat tipe memenuhi interface fmt.Stringer (materi 07).
// fmt memanggilnya otomatis saat mencetak dengan %v atau Println.
type Koordinat struct{ X, Y int }

func (k Koordinat) String() string {
	return fmt.Sprintf("(%d,%d)", k.X, k.Y)
}

// Embedding: Pengguna "memiliki" Timestamps, field dan method-nya
// langsung bisa dipakai seolah milik Pengguna sendiri.
type Timestamps struct {
	Dibuat string
}

func (t Timestamps) Info() string {
	return "dibuat pada " + t.Dibuat
}

type Pengguna struct {
	Nama string
	Timestamps
}

func main() {
	fmt.Println("== 1. Membuat struct ==")
	p1 := Produk{ID: 1, Nama: "Kopi", Harga: 25000, Stok: 10} // dengan nama field (dianjurkan)
	p2 := Produk{2, "Teh", 15000, 5}                          // urutan posisi (rawan salah)
	fmt.Println(p1.Nama, p2.Nama)
	p1.Harga = 27000 // ubah field dengan titik

	fmt.Println("\n== 2. Zero value dan cara cetak ==")
	var kosong Produk // semua field zero value
	fmt.Printf("%v\n", kosong)
	fmt.Printf("%+v\n", p1) // %+v menampilkan nama field
	fmt.Printf("%#v\n", p2) // %#v format kode Go lengkap

	fmt.Println("\n== 3. Constructor + error ==")
	if _, err := NewProduk(3, "", 1000); err != nil {
		fmt.Println("gagal:", err)
	}
	if _, err := NewProduk(3, "Gula", -5); err != nil {
		fmt.Println("gagal:", err)
	}
	p3, err := NewProduk(3, "Gula", 14000)
	if err != nil {
		fmt.Println("tidak mungkin gagal:", err)
		return
	}
	p3.Stok = 3 // p3 pointer, tapi akses field tetap pakai titik (Go otomatis deref)
	fmt.Println(p3.Label())

	fmt.Println("\n== 4. Method: value vs pointer receiver ==")
	p3.NaikkanHargaSalah(10)
	fmt.Printf("setelah NaikkanHargaSalah: %.0f (tidak berubah)\n", p3.Harga)
	p3.NaikkanHarga(10)
	fmt.Printf("setelah NaikkanHarga     : %.0f\n", p3.Harga)

	if err := p3.Kurangi(5); err != nil {
		fmt.Println("error:", err)
	}
	if err := p3.Kurangi(2); err == nil {
		fmt.Println("stok sekarang:", p3.Stok)
	}

	fmt.Println("\n== 5. JEBAKAN: range menyalin struct ==")
	daftar := []Produk{p1, p2}
	for _, p := range daftar {
		p.Stok = 0 // mengubah salinan
	}
	fmt.Println("stok tetap:", daftar[0].Stok, daftar[1].Stok)
	for i := range daftar {
		daftar[i].Stok = 0 // mengubah elemen aslinya lewat index
	}
	fmt.Println("lewat index:", daftar[0].Stok, daftar[1].Stok)

	fmt.Println("\n== 6. Map berisi struct ==")
	gudang := map[string]Produk{"kopi": p1}
	// gudang["kopi"].Stok = 99   // compile error: elemen map tidak bisa diubah langsung
	item := gudang["kopi"] // ambil salinan, ubah, simpan lagi
	item.Stok = 99
	gudang["kopi"] = item
	fmt.Println("stok kopi:", gudang["kopi"].Stok)

	fmt.Println("\n== 7. Method String() ==")
	k := Koordinat{3, 4}
	fmt.Println(k) // otomatis memanggil k.String()

	fmt.Println("\n== 8. Embedding ==")
	u := Pengguna{Nama: "Budi", Timestamps: Timestamps{Dibuat: "2026-12-19"}}
	fmt.Println(u.Nama, "|", u.Dibuat, "|", u.Info()) // Dibuat dan Info() "naik" dari Timestamps

	fmt.Println("\n== 9. Struct anonim dan perbandingan ==")
	titik := struct{ X, Y int }{1, 2} // struct sekali pakai tanpa nama tipe
	fmt.Println(titik.X, titik.Y)
	fmt.Println("Koordinat{1,2} == Koordinat{1,2}:", Koordinat{1, 2} == Koordinat{1, 2})
}
