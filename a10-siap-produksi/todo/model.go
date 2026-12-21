// Package todo berisi seluruh logika fitur todo, dipisah per lapisan:
//
//	model.go   : bentuk data
//	store.go   : penyimpanan data (sekarang di memori, nanti Postgres)
//	service.go : aturan bisnis (validasi, dll)
//	handler.go : urusan HTTP (baca request, tulis response)
package todo

// Todo adalah data yang disimpan dan dikirim ke klien.
type Todo struct {
	ID      int    `json:"id"`
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}

// Input adalah data yang boleh dikirim klien.
type Input struct {
	Judul   string `json:"judul"`
	Selesai bool   `json:"selesai"`
}
