// Materi 04: function, multiple return, dan error sebagai nilai.
//
// Go tidak punya try/catch. Function yang bisa gagal MENGEMBALIKAN error
// sebagai nilai biasa, dan pemanggil wajib memutuskan mau diapakan.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Parameter bertipe sama boleh digabung: (a, b int) = (a int, b int).
func tambah(a, b int) int {
	return a + b
}

// Multiple return: bisa mengembalikan lebih dari satu nilai.
func bagiSisa(a, b int) (int, int) {
	return a / b, a % b
}

// Named return: nama hasil ditulis di signature, sudah berisi zero value.
// "return" tanpa isi mengembalikan nilai variabel tersebut.
func luasKeliling(p, l int) (luas, keliling int) {
	luas = p * l
	keliling = 2 * (p + l)
	return
}

// Error sentinel: satu nilai error yang bisa dibandingkan oleh pemanggil.
var ErrBagiNol = errors.New("tidak bisa membagi dengan nol")

// Konvensi Go: error SELALU jadi nilai return terakhir.
// Sukses -> error = nil. Gagal -> nilai lain diisi zero value.
func bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrBagiNol
	}
	return a / b, nil
}

// fmt.Errorf membuat error berisi pesan dengan format.
// %w "membungkus" error asli, sehingga tetap bisa dikenali (dibahas di materi 08).
func parseUmur(teks string) (int, error) {
	umur, err := strconv.Atoi(teks) // string -> int
	if err != nil {
		return 0, fmt.Errorf("umur %q bukan angka: %w", teks, err)
	}
	if umur < 0 {
		return 0, fmt.Errorf("umur tidak boleh negatif: %d", umur)
	}
	return umur, nil
}

// Variadic: menerima jumlah argumen bebas. angka bertipe []int (slice).
func jumlah(angka ...int) int {
	total := 0
	for _, n := range angka {
		total += n
	}
	return total
}

// Function adalah nilai: bisa dioper sebagai parameter.
func terapkan(a, b int, operasi func(int, int) int) int {
	return operasi(a, b)
}

// Closure: function yang "mengingat" variabel di luar dirinya.
func penghitung() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// defer: ditunda sampai function selesai, dengan urutan terbalik (LIFO).
// Dipakai untuk bersih-bersih: tutup file, tutup koneksi, unlock.
func contohDefer() {
	defer fmt.Println("  defer 1 (terdaftar pertama, jalan terakhir)")
	defer fmt.Println("  defer 2 (terdaftar kedua, jalan duluan)")
	fmt.Println("  isi function")
}

func main() {
	fmt.Println("== 1. Function dasar ==")
	fmt.Println("tambah(2, 3) =", tambah(2, 3))

	fmt.Println("\n== 2. Multiple return ==")
	hasil, sisa := bagiSisa(17, 5)
	fmt.Println("17 / 5 =", hasil, "sisa", sisa)
	_, hanyaSisa := bagiSisa(20, 6) // buang yang tidak dipakai dengan _
	fmt.Println("20 % 6 =", hanyaSisa)

	fmt.Println("\n== 3. Named return ==")
	luas, keliling := luasKeliling(4, 3)
	fmt.Println("luas =", luas, "keliling =", keliling)

	fmt.Println("\n== 4. Error sebagai nilai ==")
	for _, pembagi := range []float64{2, 0} {
		h, err := bagi(10, pembagi)
		if err != nil {
			// errors.Is mengecek apakah error ini adalah ErrBagiNol.
			if errors.Is(err, ErrBagiNol) {
				fmt.Println("ditangkap:", err)
			}
			continue
		}
		fmt.Println("10 /", pembagi, "=", h)
	}

	fmt.Println("\n== 5. Error dengan konteks ==")
	for _, teks := range []string{"25", "abc", "-3"} {
		umur, err := parseUmur(teks)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("umur valid:", umur)
	}

	fmt.Println("\n== 6. Variadic ==")
	fmt.Println(jumlah(), jumlah(1), jumlah(1, 2, 3))
	nilai := []int{10, 20, 30}
	fmt.Println(jumlah(nilai...)) // "..." membongkar slice jadi argumen

	fmt.Println("\n== 7. Function sebagai nilai ==")
	kali := func(x, y int) int { return x * y } // function anonim
	fmt.Println("terapkan tambah:", terapkan(6, 7, tambah))
	fmt.Println("terapkan kali  :", terapkan(6, 7, kali))

	fmt.Println("\n== 8. Closure ==")
	a := penghitung()
	b := penghitung() // punya n sendiri
	fmt.Println(a(), a(), a())
	fmt.Println(b())

	fmt.Println("\n== 9. defer ==")
	contohDefer()
}
