// Materi 03: control flow: if, for, switch.
//
// Ringkasnya Go sengaja minimalis:
//   - perulangan hanya satu kata kunci: for (tidak ada while / do-while)
//   - kondisi TIDAK pakai tanda kurung
//   - kurung kurawal { } WAJIB, dan { harus satu baris dengan if/for/switch
package main

import "fmt"

func main() {
	fmt.Println("== 1. if / else ==")
	nilai := 78
	if nilai >= 90 {
		fmt.Println("A")
	} else if nilai >= 75 {
		fmt.Println("B")
	} else {
		fmt.Println("C")
	}

	// if dengan statement awal: variabel hanya hidup di dalam if-else ini.
	// Pola ini SANGAT sering dipakai untuk cek error nanti.
	if sisa := nilai % 2; sisa == 0 {
		fmt.Println("nilai genap, sisa =", sisa)
	} else {
		fmt.Println("nilai ganjil, sisa =", sisa)
	}
	// fmt.Println(sisa) // compile error: sisa tidak dikenal di luar if

	fmt.Println("\n== 2. for: bentuk klasik (3 bagian) ==")
	for i := 0; i < 3; i++ {
		fmt.Println("i =", i)
	}

	fmt.Println("\n== 3. for sebagai while (hanya kondisi) ==")
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println("n =", n)

	fmt.Println("\n== 4. for tanpa kondisi + break ==")
	hitung := 0
	for {
		hitung++
		if hitung == 3 {
			break // keluar dari perulangan
		}
	}
	fmt.Println("berhenti di", hitung)

	fmt.Println("\n== 5. continue ==")
	for i := 1; i <= 6; i++ {
		if i%2 == 0 {
			continue // lompat ke iterasi berikutnya
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	fmt.Println("\n== 6. for range ==")
	// Mengulang angka 0..2 (tersedia sejak Go 1.22).
	for i := range 3 {
		fmt.Println("range int:", i)
	}
	// range pada string: (index byte, rune), seperti di materi 02.
	for idx, r := range "Go!" {
		fmt.Printf("idx=%d huruf=%c\n", idx, r)
	}
	// range pada slice: (index, nilai). Slice dibahas penuh di materi 05.
	buah := []string{"apel", "jeruk", "mangga"}
	for idx, nama := range buah {
		fmt.Println(idx, nama)
	}
	// Kalau index tidak dipakai, buang dengan _
	for _, nama := range buah {
		fmt.Print(nama, ";")
	}
	fmt.Println()

	fmt.Println("\n== 7. switch ==")
	// Tidak perlu break: Go otomatis berhenti setelah satu case cocok.
	// (Beda dengan JS/PHP yang "jatuh" ke case berikutnya.)
	hari := 3
	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	default:
		fmt.Println("hari lain")
	}

	// Satu case boleh banyak nilai.
	switch hari {
	case 6, 7:
		fmt.Println("akhir pekan")
	default:
		fmt.Println("hari kerja")
	}

	// switch tanpa ekspresi = pengganti rantai if-else.
	suhu := 31
	switch {
	case suhu >= 35:
		fmt.Println("panas sekali")
	case suhu >= 28:
		fmt.Println("hangat")
	default:
		fmt.Println("sejuk")
	}

	// fallthrough: lanjut ke case berikutnya secara paksa (jarang dipakai).
	switch 1 {
	case 1:
		fmt.Println("case 1")
		fallthrough
	case 2:
		fmt.Println("case 2 (ikut jalan karena fallthrough)")
	case 3:
		fmt.Println("case 3 (tidak jalan)")
	}

	fmt.Println("\n== 8. Label: break dari perulangan bersarang ==")
luar:
	for a := 1; a <= 3; a++ {
		for b := 1; b <= 3; b++ {
			if a*b == 4 {
				fmt.Println("ketemu", a, "x", b, "= 4, hentikan semuanya")
				break luar // tanpa label, break hanya keluar dari loop dalam
			}
			fmt.Println("cek", a, "x", b)
		}
	}

	fmt.Println("\n== 9. Contoh gabungan: FizzBuzz 1..15 ==")
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Print("FizzBuzz ")
		case i%3 == 0:
			fmt.Print("Fizz ")
		case i%5 == 0:
			fmt.Print("Buzz ")
		default:
			fmt.Print(i, " ")
		}
	}
	fmt.Println()
}
