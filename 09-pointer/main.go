// Materi 09: pointer.
//
// Kamu sudah bertemu pointer di beberapa tempat:
//   - flag.String mengembalikan *string          (materi 01)
//   - func (p *Produk) Kurangi(...)              (materi 06)
//   - &Produk{...} di constructor                (materi 06)
//
// Materi ini merangkum semuanya.
//
// Aturan dasar: di Go SEMUA nilai disalin saat dioper ke function.
// Pointer = nilai yang isinya alamat memori, jadi yang disalin hanya alamatnya.
// Tidak ada aritmetika pointer seperti di C.
package main

import "fmt"

type Titik struct{ X, Y int }

func tambahNilai(n int) { n++ }  // mengubah salinan
func tambahPtr(n *int)  { *n++ } // mengubah aslinya

func tukar(a, b *int) { *a, *b = *b, *a }

func geser(t *Titik, dx int) {
	t.X += dx // sama dengan (*t).X += dx, Go otomatis dereference
}

// Slice dan map sudah berisi pointer ke data di dalamnya.
func isiMap(m map[string]int) { m["baru"] = 1 }      // terlihat oleh pemanggil
func ubahIsi(s []int)         { s[0] = 100 }         // terlihat
func resetSalah(s []int)      { s = nil }            // hanya mengubah salinan header slice
func tambahAkhir(s *[]int)    { *s = append(*s, 9) } // perlu pointer agar append terlihat

type Profil struct {
	Nama string
	Umur *int // nil = "tidak diisi", beda dengan 0
}

func (p Profil) Info() string {
	if p.Umur == nil {
		return p.Nama + ": umur tidak diisi"
	}
	return fmt.Sprintf("%s: umur %d", p.Nama, *p.Umur)
}

// Menjalankan f dan menangkap panic, supaya demo nil pointer tidak mematikan program.
func aman(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  panic:", r)
		}
	}()
	f()
}

func main() {
	fmt.Println("== 1. & dan * ==")
	x := 10
	p := &x // p menyimpan alamat x, tipenya *int
	fmt.Println("  x =", x, "| *p =", *p, "| p == nil?", p == nil)
	*p = 20 // ubah x lewat pointer
	fmt.Println("  setelah *p = 20, x =", x)

	fmt.Println("\n== 2. Dioper by value vs pointer ==")
	a := 1
	tambahNilai(a)
	fmt.Println("  tambahNilai:", a)
	tambahPtr(&a)
	fmt.Println("  tambahPtr  :", a)
	m, n := 3, 7
	tukar(&m, &n)
	fmt.Println("  tukar(3, 7):", m, n)

	fmt.Println("\n== 3. Pointer ke struct ==")
	t := Titik{1, 2}
	geser(&t, 5)
	fmt.Println(" ", t)
	pt := &t
	fmt.Println("  pt.X =", pt.X, "| (*pt).X =", (*pt).X) // keduanya sama

	fmt.Println("\n== 4. Cara membuat pointer ==")
	i1 := new(int) // pointer ke int dengan zero value
	*i1 = 7
	t2 := &Titik{3, 4} // pointer ke struct literal (paling sering dipakai)
	fmt.Println(" ", *i1, *t2)

	fmt.Println("\n== 5. nil pointer ==")
	var kosong *Titik
	fmt.Println("  kosong == nil:", kosong == nil)
	aman(func() { fmt.Println(kosong.X) }) // membaca lewat nil = panic
	if kosong != nil {
		fmt.Println(kosong.X)
	} else {
		fmt.Println("  dicek dulu, aman")
	}

	fmt.Println("\n== 6. Pointer sebagai nilai opsional ==")
	nol := 0
	p1 := Profil{"Ani", &nol}
	p2 := Profil{"Budi", nil}
	fmt.Println(" ", p1.Info())
	fmt.Println(" ", p2.Info()) // beda dengan umur 0

	fmt.Println("\n== 7. Slice dan map sudah 'pointer' ==")
	peta := map[string]int{}
	isiMap(peta)
	fmt.Println("  map setelah isiMap:", peta)

	s := []int{1, 2, 3}
	ubahIsi(s)
	fmt.Println("  ubahIsi    :", s)
	resetSalah(s)
	fmt.Println("  resetSalah :", s, "(tidak berubah)")
	tambahAkhir(&s)
	fmt.Println("  tambahAkhir:", s)

	fmt.Println("\n== 8. []Titik vs []*Titik ==")
	nilai := []Titik{{1, 1}, {2, 2}}
	for _, v := range nilai {
		v.X = 99 // salinan
	}
	fmt.Println("  []Titik  :", nilai)
	ptrs := []*Titik{{1, 1}, {2, 2}}
	for _, v := range ptrs {
		v.X = 99 // v pointer ke elemen asli
	}
	fmt.Println("  []*Titik :", *ptrs[0], *ptrs[1])

	fmt.Println("\n== 9. Variabel loop (sejak Go 1.22) ==")
	var alamat []*int
	for i := 0; i < 3; i++ {
		alamat = append(alamat, &i) // tiap iterasi punya i sendiri
	}
	for _, q := range alamat {
		fmt.Print(*q, " ") // Go < 1.22 mencetak "3 3 3"
	}
	fmt.Println()

	fmt.Println("\n== 10. Membandingkan pointer ==")
	v1 := 5
	pa, pb := &v1, &v1
	v2 := 5
	pc := &v2
	fmt.Println("  pa == pb (alamat sama)  :", pa == pb)
	fmt.Println("  pa == pc (alamat beda)  :", pa == pc)
	fmt.Println("  *pa == *pc (isi sama)   :", *pa == *pc)
	*pb = 50 // pa dan pb menunjuk variabel yang sama
	fmt.Println("  setelah *pb = 50, *pa   :", *pa)
}
