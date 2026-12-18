// Materi 08: error handling lanjutan.
//
// Prinsip utama:
//  1. Tambahkan konteks di setiap lapisan dengan fmt.Errorf("...: %w", err)
//  2. Kenali jenis error dengan errors.Is (nilai tertentu) dan errors.As (tipe tertentu)
//  3. Putuskan/ubah error di satu tempat (misalnya handler), jangan di mana-mana
package main

import (
	"errors"
	"fmt"
)

// ---------- Jenis-jenis error ----------

// 1) Sentinel error: nilai tetap yang bisa dibandingkan.
var (
	ErrTidakDitemukan = errors.New("tidak ditemukan")
	ErrDilarang       = errors.New("dilarang")
)

// 2) Tipe error khusus: membawa data tambahan.
type ErrValidasi struct {
	Field string
	Pesan string
}

func (e *ErrValidasi) Error() string {
	return fmt.Sprintf("validasi %s: %s", e.Field, e.Pesan)
}

// 3) Tipe error yang membungkus error lain: wajib punya Unwrap().
type ErrDB struct {
	Query string
	Err   error
}

func (e *ErrDB) Error() string { return fmt.Sprintf("db error pada %q: %v", e.Query, e.Err) }
func (e *ErrDB) Unwrap() error { return e.Err }

// ---------- Simulasi tiga lapisan: repository -> service -> handler ----------

func cariPengguna(id int) (string, error) {
	switch {
	case id <= 0:
		return "", &ErrValidasi{Field: "id", Pesan: "harus positif"}
	case id == 99:
		return "", fmt.Errorf("repo: pengguna %d: %w", id, ErrTidakDitemukan)
	case id == 500:
		return "", &ErrDB{Query: "SELECT * FROM users", Err: errors.New("koneksi terputus")}
	}
	return "Budi", nil
}

func ambilProfil(id int) (string, error) {
	nama, err := cariPengguna(id)
	if err != nil {
		// Tambah konteks lalu KEMBALIKAN. Jangan log di sini lalu return juga,
		// nanti error yang sama tercatat berkali-kali.
		return "", fmt.Errorf("ambilProfil: %w", err)
	}
	return nama, nil
}

// Handler: satu-satunya tempat yang menerjemahkan error menjadi keputusan.
// Nanti di materi HTTP, ini menjadi status code.
func statusDari(err error) (int, string) {
	var ev *ErrValidasi
	var edb *ErrDB

	switch {
	case err == nil:
		return 200, "OK"
	case errors.Is(err, ErrTidakDitemukan):
		return 404, "tidak ditemukan"
	case errors.As(err, &ev):
		return 400, "input salah di field " + ev.Field
	case errors.As(err, &edb):
		return 503, "database bermasalah"
	default:
		return 500, "kesalahan internal"
	}
}

// ---------- Contoh lain ----------

func validasiForm(nama, email string) error {
	var errs []error
	if nama == "" {
		errs = append(errs, &ErrValidasi{"nama", "wajib diisi"})
	}
	if email == "" {
		errs = append(errs, &ErrValidasi{"email", "wajib diisi"})
	}
	return errors.Join(errs...) // nil kalau errs kosong
}

// recover hanya bekerja di dalam function yang di-defer.
// Named return dipakai supaya defer bisa mengisi err.
func bagiAman(a, b int) (hasil int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic ditangkap: %v", r)
		}
	}()
	return a / b, nil // b == 0 -> runtime panic
}

// Jebakan "typed nil": mengembalikan pointer nil sebagai error.
func buatSalah(gagal bool) error {
	var e *ErrValidasi // nil
	if gagal {
		e = &ErrValidasi{"x", "salah"}
	}
	return e // BUG: error berisi (tipe *ErrValidasi, nilai nil) != nil
}

func buatBenar(gagal bool) error {
	if gagal {
		return &ErrValidasi{"x", "salah"}
	}
	return nil // kembalikan nil literal
}

func main() {
	fmt.Println("== 1. Rantai error ==")
	_, err := ambilProfil(99)
	fmt.Println(" ", err)
	fmt.Println("  satu lapis dibuka:", errors.Unwrap(err))

	fmt.Println("\n== 2. Membungkus dengan w vs v ==")
	asli := ErrTidakDitemukan
	dengan := fmt.Errorf("konteks: %w", asli)
	tanpa := fmt.Errorf("konteks: %v", asli) // hanya teks, rantai putus
	fmt.Println("  pakai w, Is:", errors.Is(dengan, asli))
	fmt.Println("  pakai v, Is:", errors.Is(tanpa, asli))

	fmt.Println("\n== 3. errors.Is vs == ==")
	fmt.Println("  err == ErrTidakDitemukan  :", err == ErrTidakDitemukan)
	fmt.Println("  errors.Is(err, Err...)    :", errors.Is(err, ErrTidakDitemukan))

	fmt.Println("\n== 4. errors.As: ambil error bertipe tertentu ==")
	_, err = ambilProfil(0)
	var ev *ErrValidasi
	if errors.As(err, &ev) {
		fmt.Printf("  field=%q pesan=%q\n", ev.Field, ev.Pesan)
	}
	_, err = ambilProfil(500)
	var edb *ErrDB
	if errors.As(err, &edb) {
		fmt.Println("  query:", edb.Query, "| penyebab:", errors.Unwrap(edb))
	}

	fmt.Println("\n== 5. Satu tempat menerjemahkan error ==")
	for _, id := range []int{1, 0, 99, 500} {
		_, err := ambilProfil(id)
		kode, ket := statusDari(err)
		fmt.Printf("  id=%-3d -> %d %s\n", id, kode, ket)
	}

	fmt.Println("\n== 6. errors.Join: banyak error sekaligus ==")
	err = validasiForm("", "")
	fmt.Println(err)
	fmt.Println("  nil kalau valid:", validasiForm("Budi", "b@x.id") == nil)

	fmt.Println("\n== 7. panic dan recover ==")
	hasil, err := bagiAman(10, 2)
	fmt.Println("  10/2 =", hasil, err)
	hasil, err = bagiAman(10, 0)
	fmt.Println("  10/0 =", hasil, "|", err)

	fmt.Println("\n== 8. Jebakan typed nil ==")
	fmt.Println("  buatSalah(false) == nil:", buatSalah(false) == nil)
	fmt.Println("  buatBenar(false) == nil:", buatBenar(false) == nil)
}
