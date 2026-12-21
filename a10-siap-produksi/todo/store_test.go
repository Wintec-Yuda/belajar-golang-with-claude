package todo

import (
	"context"
	"sync" // BARU: WaitGroup untuk menunggu banyak goroutine selesai
	"testing"
)

// Test ini hanya bermakna kalau dijalankan dengan -race:
//
//	make test p=a10-siap-produksi a="-race"
//
// Ini versi otomatis dari beban.sh di A5: 50 goroutine menambah todo bersamaan.
func TestMemoryStore_TambahBersamaan(t *testing.T) {
	store := NewMemoryStore() // awalnya berisi 2 todo
	const jumlah = 50

	var wg sync.WaitGroup
	for i := 0; i < jumlah; i++ {
		wg.Add(1) // BARU: "ada satu pekerjaan lagi"
		go func() {
			defer wg.Done() // BARU: "pekerjaan ini selesai"
			store.Tambah(context.Background(), Input{Judul: "x"})
		}()
	}
	wg.Wait() // BARU: tunggu sampai semua Done

	daftar, _ := store.Daftar(context.Background())
	if len(daftar) != 2+jumlah {
		t.Fatalf("jumlah todo = %d, ingin %d", len(daftar), 2+jumlah)
	}
	// Semua id harus unik: tidak boleh ada dua todo berebut id yang sama.
	terlihat := map[int]bool{}
	for _, td := range daftar {
		if terlihat[td.ID] {
			t.Fatalf("id %d muncul dua kali", td.ID)
		}
		terlihat[td.ID] = true
	}
}

func TestMemoryStore_DaftarMengembalikanSalinan(t *testing.T) {
	store := NewMemoryStore()

	daftar, _ := store.Daftar(context.Background())
	daftar[0].Judul = "DIUBAH DARI LUAR"

	asli, _ := store.Cari(context.Background(), 1)
	if asli.Judul == "DIUBAH DARI LUAR" {
		t.Error("mengubah hasil Daftar() ikut mengubah data di store; seharusnya salinan")
	}
}
