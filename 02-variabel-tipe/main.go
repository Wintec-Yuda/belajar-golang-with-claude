// Materi 02: variabel, tipe data, konstanta, dan zero value.
//
// Go itu STATICALLY TYPED: tipe tiap variabel ditentukan saat compile
// dan tidak bisa berubah. Tidak ada "any" otomatis seperti di JS.
package main

import (
	"fmt"
	"math"
	"unicode/utf8"
)

// Konstanta di level package. Nilainya harus diketahui saat compile.
const AppName = "belajar-golang"

// iota: penghitung otomatis di dalam blok const, mulai dari 0.
// Trik klasik untuk membuat satuan ukuran atau enum.
const (
	_  = iota             // 0, dibuang dengan blank identifier
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB                    // 1 << 20 (rumus diulang otomatis)
	GB                    // 1 << 30
)

// Enum ala Go: konstanta bertipe + iota.
const (
	Senin  = iota // 0
	Selasa        // 1
	Rabu          // 2
)

func main() {
	fmt.Println("== 1. Zero value ==")
	// Variabel yang dideklarasikan tanpa nilai TIDAK undefined/null.
	// Ia otomatis berisi "zero value" sesuai tipenya.
	var i int
	var f float64
	var s string
	var b bool
	var p *int
	fmt.Printf("int=%v float=%v string=%q bool=%v pointer=%v\n", i, f, s, b, p)

	fmt.Println("\n== 2. Cara mendeklarasikan variabel ==")
	var umur int = 25    // lengkap: var nama tipe = nilai
	var kota = "Bandung" // tipe ditebak dari nilai
	tinggi := 170.5      // := hanya boleh DI DALAM function
	x, y := 3, 4         // beberapa sekaligus
	fmt.Printf("umur=%d (%T), kota=%s (%T), tinggi=%.1f (%T), x+y=%d\n",
		umur, umur, kota, kota, tinggi, tinggi, x+y)

	// Go menolak variabel yang dideklarasikan tapi tidak dipakai.
	// Kalau terpaksa, buang dengan blank identifier:
	_ = tinggi

	fmt.Println("\n== 3. Tipe numerik ==")
	// int mengikuti arsitektur (64 bit di mesin modern). Ada juga
	// int8, int16, int32, int64, uint8, uint16, ... untuk ukuran pasti.
	var kecil uint8 = 255
	kecil++ // melewati batas: tidak error, nilainya wrap ke 0
	fmt.Println("uint8 255 + 1 =", kecil)
	fmt.Println("batas int64   =", int64(math.MaxInt64))

	fmt.Println("\n== 4. Konversi tipe harus EKSPLISIT ==")
	harga := 10
	diskon := 0.15
	// harga * diskon  -> compile error: int dan float64 tidak boleh dicampur.
	total := float64(harga) * (1 - diskon)
	fmt.Printf("total=%.2f\n", total)

	fmt.Println("7 / 2          =", 7/2)          // pembagian integer: 3
	fmt.Println("float64(7) / 2 =", float64(7)/2) // 3.5
	kurang := 3.99
	fmt.Println("int(3.99)      =", int(kurang)) // dipotong, bukan dibulatkan: 3

	fmt.Println("\n== 5. String, byte, dan rune ==")
	teks := "héllo 👋"
	// len() menghitung BYTE, bukan karakter. é = 2 byte, 👋 = 4 byte.
	fmt.Println("len (byte)  =", len(teks))
	fmt.Println("jumlah rune =", utf8.RuneCountInString(teks))
	// Mengindeks string memberi satu byte (uint8), bukan karakter.
	fmt.Println("teks[0]     =", teks[0], "->", string(rune(teks[0])))
	// 'h' (kutip satu) = rune (satu karakter Unicode, alias int32).
	// "h" (kutip dua)  = string.
	var huruf rune = 'h'
	fmt.Printf("rune 'h' = %d (%T)\n", huruf, huruf)
	// range pada string mengiterasi per RUNE, bukan per byte.
	for idx, r := range "hé👋" {
		fmt.Printf("  index byte %d -> %c\n", idx, r)
	}

	fmt.Println("\n== 6. Konstanta ==")
	fmt.Println("AppName =", AppName)
	fmt.Println("KB, MB, GB =", KB, MB, GB)
	fmt.Println("Senin, Selasa, Rabu =", Senin, Selasa, Rabu)
	// Konstanta tanpa tipe (untyped) fleksibel: boleh jadi float32 maupun float64.
	const pi = 3.14159265358979
	var pi32 float32 = pi
	var pi64 float64 = pi
	fmt.Println("float32:", pi32, "| float64:", pi64)

	fmt.Println("\n== 7. Shadowing ==")
	n := 1
	if n := 10; n > 5 { // n baru, hanya hidup di dalam blok if ini
		fmt.Println("n di dalam if =", n)
	}
	fmt.Println("n di luar if  =", n) // tetap 1
}
