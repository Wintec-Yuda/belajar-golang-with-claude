// Materi 07: interface.
//
// Interface = kumpulan method yang harus dimiliki sebuah tipe.
// Beda dengan Java/TypeScript: TIDAK ADA kata "implements".
// Tipe otomatis memenuhi interface kalau method-nya lengkap (implicit).
package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

// ---------- Bagian 1: interface dan polimorfisme ----------

type Bentuk interface {
	Luas() float64
	Keliling() float64
}

type Persegi struct{ Sisi float64 }
type Lingkaran struct{ R float64 }

func (p Persegi) Luas() float64     { return p.Sisi * p.Sisi }
func (p Persegi) Keliling() float64 { return 4 * p.Sisi }

func (l Lingkaran) Luas() float64     { return math.Pi * l.R * l.R }
func (l Lingkaran) Keliling() float64 { return 2 * math.Pi * l.R }

// Pengecekan saat compile: kalau Lingkaran kurang method, baris ini error.
// Tidak ada biaya saat program jalan.
var _ Bentuk = Lingkaran{}

// Function menerima interface, jadi bisa dipakai oleh tipe apa pun yang cocok.
func cetakInfo(b Bentuk) {
	fmt.Printf("  %T: luas=%.2f keliling=%.2f\n", b, b.Luas(), b.Keliling())
}

// ---------- Bagian 3: type switch ----------

func deskripsi(v any) string { // any = interface{} = tipe apa saja
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case Bentuk:
		return fmt.Sprintf("bentuk dengan luas %.1f", x.Luas())
	case error:
		return "error: " + x.Error()
	default:
		return fmt.Sprintf("tipe lain: %T", x)
	}
}

// ---------- Bagian 4: error ADALAH interface ----------
// type error interface { Error() string }

type ErrStokKurang struct {
	Produk string
	Sisa   int
}

func (e ErrStokKurang) Error() string {
	return fmt.Sprintf("stok %s kurang, sisa %d", e.Produk, e.Sisa)
}

func ambil(produk string, stok, minta int) error {
	if minta > stok {
		return ErrStokKurang{Produk: produk, Sisa: stok}
	}
	return nil
}

// ---------- Bagian 5: interface untuk dependency injection ----------
// Pola yang sama dengan provider/service di NestJS atau interface di Laravel.

type Pengirim interface {
	Kirim(tujuan, pesan string) error
}

// Implementasi "asli" (di sini hanya mencetak).
type EmailPengirim struct{}

func (EmailPengirim) Kirim(tujuan, pesan string) error {
	fmt.Printf("  [EMAIL ke %s] %s\n", tujuan, pesan)
	return nil
}

// Implementasi palsu untuk testing: hanya mencatat, tidak mengirim apa pun.
type PengirimPalsu struct {
	Terkirim []string
}

func (p *PengirimPalsu) Kirim(tujuan, pesan string) error {
	p.Terkirim = append(p.Terkirim, tujuan+": "+pesan)
	return nil
}

// Layanan hanya tahu interface Pengirim, bukan implementasinya.
type Layanan struct {
	pengirim Pengirim
}

func NewLayanan(p Pengirim) *Layanan {
	return &Layanan{pengirim: p}
}

func (s *Layanan) Daftar(email string) error {
	return s.pengirim.Kirim(email, "Selamat datang!")
}

// ---------- Bagian 6: method set dan pointer receiver ----------

type Penambah interface{ Tambah() }

type Counter struct{ n int }

func (c *Counter) Tambah() { c.n++ } // pointer receiver

// ---------- Bagian 7: interface dari standard library ----------

// io.Writer: interface dengan satu method Write([]byte) (int, error).
// File, network, buffer, response HTTP, semuanya memenuhinya.
func tulis(w io.Writer, teks string) {
	fmt.Fprintln(w, teks)
}

func main() {
	fmt.Println("== 1. Polimorfisme ==")
	daftar := []Bentuk{Persegi{4}, Lingkaran{2}, Persegi{1.5}}
	total := 0.0
	for _, b := range daftar {
		cetakInfo(b)
		total += b.Luas()
	}
	fmt.Printf("  total luas = %.2f\n", total)

	fmt.Println("\n== 2. Type assertion ==")
	var b Bentuk = Lingkaran{3}
	if l, ok := b.(Lingkaran); ok { // ok=false kalau bukan Lingkaran (tanpa panic)
		fmt.Println("  ini lingkaran, jari-jari", l.R)
	}
	if _, ok := b.(Persegi); !ok {
		fmt.Println("  bukan persegi")
	}

	fmt.Println("\n== 3. Type switch ==")
	for _, v := range []any{42, "halo", Persegi{3}, fmt.Errorf("gagal"), nil, 3.14} {
		fmt.Println(" ", deskripsi(v))
	}

	fmt.Println("\n== 4. error adalah interface ==")
	err := ambil("kopi", 3, 5)
	fmt.Println(" ", err)
	if e, ok := err.(ErrStokKurang); ok { // ambil data khusus dari error
		fmt.Println("  sisa yang tersedia:", e.Sisa)
	}
	fmt.Println("  tidak error:", ambil("kopi", 10, 5) == nil)

	fmt.Println("\n== 5. Interface untuk menukar implementasi ==")
	asli := NewLayanan(EmailPengirim{})
	_ = asli.Daftar("budi@contoh.id")

	palsu := &PengirimPalsu{}
	uji := NewLayanan(palsu)
	_ = uji.Daftar("sari@contoh.id")
	fmt.Println("  tercatat di palsu:", palsu.Terkirim)

	fmt.Println("\n== 6. Method set: pointer receiver ==")
	var p Penambah = &Counter{} // harus &Counter{}, bukan Counter{}
	p.Tambah()
	p.Tambah()
	fmt.Println("  counter =", p.(*Counter).n)
	// var q Penambah = Counter{}  // compile error: Tambah punya pointer receiver

	fmt.Println("\n== 7. io.Writer: satu function, banyak tujuan ==")
	tulis(os.Stdout, "  ke layar")
	var sb strings.Builder
	tulis(&sb, "ke string")
	fmt.Printf("  isi builder: %q\n", sb.String())

	fmt.Println("\n== 8. Jebakan: interface berisi nil pointer ==")
	var ptr *Persegi // nil
	var bentuk Bentuk = ptr
	fmt.Println("  ptr == nil   :", ptr == nil)
	fmt.Println("  bentuk == nil:", bentuk == nil) // false! interface punya tipe (*Persegi)
}
