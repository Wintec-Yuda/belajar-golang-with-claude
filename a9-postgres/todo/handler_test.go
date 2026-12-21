package todo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest" // BARU: alat uji HTTP bawaan, tanpa menyalakan server
	"strings"
	"testing"
)

// serverUji merakit handler asli dengan MemoryStore baru (berisi 2 todo awal).
// Setiap test memanggilnya sendiri, jadi datanya selalu bersih dan test tidak saling memengaruhi.
func serverUji() *http.ServeMux {
	mux := http.NewServeMux()
	NewHandler(NewService(NewMemoryStore())).Daftarkan(mux)
	return mux
}

// kirim mensimulasikan satu request ke mux dan mengembalikan rekaman responsenya.
func kirim(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	// BARU: httptest.NewRequest membuat *http.Request palsu (tanpa jaringan).
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	// BARU: ResponseRecorder = ResponseWriter yang menyimpan status, header, dan body.
	rec := httptest.NewRecorder()
	// Lewat mux.ServeHTTP agar {id} (PathValue) terisi, sama seperti di server sungguhan.
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler_Status(t *testing.T) {
	kasus := []struct {
		nama   string
		method string
		path   string
		body   string
		want   int
	}{
		{"daftar", "GET", "/todos", "", 200},
		{"detail ada", "GET", "/todos/2", "", 200},
		{"detail tidak ada", "GET", "/todos/99", "", 404},
		{"id bukan angka", "GET", "/todos/abc", "", 400},
		{"tambah valid", "POST", "/todos", `{"judul":"baru"}`, 201},
		{"tambah judul kosong", "POST", "/todos", `{"judul":"  "}`, 400},
		{"tambah bukan json", "POST", "/todos", `bukan json`, 400},
		{"ubah ada", "PUT", "/todos/1", `{"judul":"ubah","selesai":true}`, 200},
		{"ubah tidak ada", "PUT", "/todos/99", `{"judul":"x"}`, 404},
		{"hapus ada", "DELETE", "/todos/1", "", 204},
		{"hapus tidak ada", "DELETE", "/todos/99", "", 404},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			rec := kirim(serverUji(), k.method, k.path, k.body)
			if rec.Code != k.want {
				t.Errorf("status = %d, ingin %d (body: %s)", rec.Code, k.want, rec.Body)
			}
		})
	}
}

func TestHandler_DetailIsiJSON(t *testing.T) {
	rec := kirim(serverUji(), "GET", "/todos/2", "")

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	// BARU: decode body response kembali ke struct untuk memeriksa isinya.
	var got Todo
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("body bukan JSON valid: %v", err)
	}
	if got.ID != 2 || got.Judul != "Belajar JSON" {
		t.Errorf("got %+v", got)
	}
}

// Alur beruntun: tes satu skenario utuh (tambah lalu ambil lagi, lalu hapus).
func TestHandler_AlurTambahLaluAmbilLaluHapus(t *testing.T) {
	mux := serverUji()

	rec := kirim(mux, "POST", "/todos", `{"judul":"  rapikan  "}`)
	if rec.Code != 201 {
		t.Fatalf("POST status = %d", rec.Code)
	}
	lokasi := rec.Header().Get("Location")
	if lokasi != "/todos/3" {
		t.Fatalf("Location = %q, ingin /todos/3", lokasi)
	}

	rec = kirim(mux, "GET", lokasi, "")
	var got Todo
	json.NewDecoder(rec.Body).Decode(&got)
	if got.Judul != "rapikan" {
		t.Errorf("judul = %q, ingin \"rapikan\" (spasi harus terpangkas)", got.Judul)
	}

	if rec := kirim(mux, "DELETE", lokasi, ""); rec.Code != 204 {
		t.Errorf("DELETE status = %d", rec.Code)
	}
	if rec := kirim(mux, "GET", lokasi, ""); rec.Code != 404 {
		t.Errorf("GET setelah hapus = %d, ingin 404", rec.Code)
	}
}

// BARU: kalau database rusak, klien harus menerima 500 dengan pesan generik,
// dan detail error (di sini: "koneksi putus") TIDAK boleh bocor ke klien.
func TestHandler_ErrorStore500TanpaBocor(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewService(&storeRusak{})).Daftarkan(mux)

	rec := kirim(mux, "GET", "/todos", "")

	if rec.Code != 500 {
		t.Fatalf("status = %d, ingin 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "koneksi putus") {
		t.Errorf("detail error bocor ke klien: %s", rec.Body)
	}
}
