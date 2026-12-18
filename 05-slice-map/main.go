// Materi 05: array, slice, dan map.
//
//	array : panjang TETAP, jarang dipakai langsung
//	slice : panjang dinamis, mirip array di JS (yang paling sering dipakai)
//	map   : pasangan key -> value, mirip object/Map di JS
package main

import (
	"fmt"
	"maps"
	"slices"
)

// Mengubah elemen slice di dalam function terlihat oleh pemanggil,
// karena slice menunjuk ke array yang sama.
func ubahPertama(s []int) {
	s[0] = 999
}

// Tapi hasil append TIDAK terlihat, kecuali slice barunya dikembalikan.
func tambahSatu(s []int) []int {
	return append(s, 1)
}

func main() {
	fmt.Println("== 1. Array ==")
	var arr [3]int // panjang bagian dari tipe: [3]int beda dengan [4]int
	arr[0] = 10
	salinan := arr // array disalin SELURUHNYA
	salinan[0] = 77
	fmt.Println("arr =", arr, "salinan =", salinan)

	fmt.Println("\n== 2. Slice: len, cap, append ==")
	var angka []int // nil slice, sudah bisa di-append
	fmt.Println("nil?", angka == nil, "len =", len(angka))
	for i := 1; i <= 5; i++ {
		angka = append(angka, i) // hasil append WAJIB ditampung
		// cap = kapasitas array di belakang; membesar otomatis kalau penuh
		fmt.Printf("len=%d cap=%d %v\n", len(angka), cap(angka), angka)
	}

	fmt.Println("\n== 3. Memotong slice: s[awal:akhir] ==")
	huruf := []string{"a", "b", "c", "d", "e"}
	fmt.Println("huruf[1:3] =", huruf[1:3]) // akhir tidak ikut
	fmt.Println("huruf[:2]  =", huruf[:2])
	fmt.Println("huruf[3:]  =", huruf[3:])

	fmt.Println("\n== 4. JEBAKAN: potongan berbagi memori ==")
	asli := []int{1, 2, 3, 4}
	potong := asli[0:2] // BUKAN salinan
	potong[0] = 100
	fmt.Println("asli =", asli) // ikut berubah!

	potong = append(potong, 200) // cap masih ada, jadi menimpa asli[2]
	fmt.Println("asli =", asli, "potong =", potong)

	aman := slices.Clone(asli[0:2]) // salinan sungguhan
	aman[0] = -1
	fmt.Println("asli =", asli, "aman =", aman)

	fmt.Println("\n== 5. Slice sebagai parameter ==")
	data := []int{1, 2, 3}
	ubahPertama(data)
	fmt.Println("setelah ubahPertama:", data)
	tambahSatu(data) // hasilnya dibuang
	fmt.Println("append dibuang     :", data)
	data = tambahSatu(data)
	fmt.Println("append ditampung   :", data)

	fmt.Println("\n== 6. make, sort, contains, hapus elemen ==")
	// make(tipe, len, cap): siapkan kapasitas kalau jumlahnya sudah diketahui.
	kuadrat := make([]int, 0, 5)
	for i := range 5 {
		kuadrat = append(kuadrat, i*i)
	}
	fmt.Println("kuadrat:", kuadrat, "cap =", cap(kuadrat))

	skor := []int{40, 90, 10, 70}
	slices.Sort(skor)
	fmt.Println("urut   :", skor)
	fmt.Println("ada 70?", slices.Contains(skor, 70))
	skor = slices.Delete(skor, 1, 2) // hapus indeks 1 (akhir tidak ikut)
	fmt.Println("hapus  :", skor)

	fmt.Println("\n== 7. Map dasar ==")
	umur := map[string]int{
		"budi": 30,
		"sari": 25,
	}
	umur["andi"] = 40 // tambah / ubah
	delete(umur, "budi")
	fmt.Println(umur, "len =", len(umur))

	fmt.Println("\n== 8. Comma ok: key ada atau tidak ==")
	// Key yang tidak ada mengembalikan zero value, BUKAN error.
	fmt.Println("umur tono =", umur["tono"])
	if u, ok := umur["sari"]; ok {
		fmt.Println("sari ada, umur", u)
	}
	if _, ok := umur["tono"]; !ok {
		fmt.Println("tono tidak ada")
	}

	fmt.Println("\n== 9. Iterasi map ==")
	// Urutan range pada map SENGAJA acak. Kalau butuh urut, urutkan key-nya.
	for _, nama := range slices.Sorted(maps.Keys(umur)) {
		fmt.Println(nama, umur[nama])
	}

	fmt.Println("\n== 10. Pola umum: hitung dan kelompokkan ==")
	kata := []string{"go", "php", "go", "js", "go"}
	hitung := map[string]int{} // map kosong, siap diisi
	for _, k := range kata {
		hitung[k]++ // mulai dari zero value 0
	}
	fmt.Println(hitung) // Println mencetak map dengan key terurut

	perHuruf := make(map[byte][]string)
	for _, nama := range []string{"ani", "budi", "agus"} {
		perHuruf[nama[0]] = append(perHuruf[nama[0]], nama)
	}
	fmt.Println("a:", perHuruf['a'], "b:", perHuruf['b'])

	// PERINGATAN: "var m map[string]int" menghasilkan nil map.
	// Membaca boleh, tapi MENULIS ke nil map membuat program panic.
}
