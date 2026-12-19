// Materi 10: goroutine dan channel (konkurensi).
//
//	goroutine : "thread" super ringan, dibuat dengan kata kunci go
//	channel   : pipa untuk mengirim data antar goroutine
//	select    : menunggu beberapa channel sekaligus
//	context   : membatalkan pekerjaan / menerapkan timeout
//
// Slogan Go: "Don't communicate by sharing memory;
// share memory by communicating."
package main

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// ---------- Bagian 5: producer yang mengembalikan channel ----------

// <-chan int = channel yang hanya bisa DIBACA oleh pemanggil.
func produsen(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // penerima tahu tidak ada data lagi
		for i := 1; i <= n; i++ {
			ch <- i * i
		}
	}()
	return ch
}

// ---------- Bagian 6: worker pool ----------

// jobs hanya dibaca (<-chan), results hanya ditulis (chan<-).
func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		time.Sleep(5 * time.Millisecond) // pura-pura bekerja
		results <- j * j
	}
}

// ---------- Bagian 8: context ----------

func tunggu(ctx context.Context, lama time.Duration) error {
	select {
	case <-time.After(lama):
		return nil // pekerjaan selesai
	case <-ctx.Done():
		return ctx.Err() // dibatalkan atau timeout
	}
}

// ---------- Data race (hanya dijalankan dengan flag -tidakaman) ----------

func hitungTidakAman() int {
	total := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			total++ // DATA RACE: baca-ubah-tulis tanpa pengaman
		}()
	}
	wg.Wait()
	return total
}

func main() {
	tidakAman := flag.Bool("tidakaman", false, "jalankan demo data race (pakai: make race)")
	flag.Parse()

	if *tidakAman {
		fmt.Println("hasil (seharusnya 1000):", hitungTidakAman())
		return
	}

	fmt.Println("== 1. goroutine + WaitGroup ==")
	var wg sync.WaitGroup
	hasil := make([]string, 3)
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hasil[i] = fmt.Sprintf("goroutine %d selesai", i) // tiap goroutine menulis slot sendiri
		}()
	}
	wg.Wait() // tanpa ini, main berakhir dan goroutine ikut mati
	for _, h := range hasil {
		fmt.Println(" ", h)
	}

	fmt.Println("\n== 2. Berbagi variabel: Mutex dan atomic ==")
	var mu sync.Mutex
	totalMutex := 0
	var totalAtomic atomic.Int64
	var wg2 sync.WaitGroup
	for range 1000 {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			mu.Lock()
			totalMutex++
			mu.Unlock()
			totalAtomic.Add(1)
		}()
	}
	wg2.Wait()
	fmt.Println("  mutex :", totalMutex)
	fmt.Println("  atomic:", totalAtomic.Load())

	fmt.Println("\n== 3. Channel tanpa buffer ==")
	ch := make(chan string)
	go func() {
		ch <- "halo dari goroutine" // menunggu sampai ada yang menerima
	}()
	fmt.Println(" ", <-ch) // menunggu sampai ada yang mengirim

	fmt.Println("\n== 4. Channel dengan buffer ==")
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2 // buffer penuh; kirim ketiga akan menunggu selamanya (deadlock)
	fmt.Println("  len =", len(buf), "cap =", cap(buf))
	fmt.Println("  ambil:", <-buf, <-buf)

	fmt.Println("\n== 5. range pada channel dan close ==")
	for v := range produsen(5) { // berhenti sendiri saat channel di-close
		fmt.Print(v, " ")
	}
	fmt.Println()
	tutup := make(chan int, 1)
	tutup <- 7
	close(tutup)
	v1, ok1 := <-tutup
	v2, ok2 := <-tutup // sudah kosong dan tertutup
	fmt.Println("  ", v1, ok1, "|", v2, ok2)

	fmt.Println("\n== 6. Worker pool ==")
	jobs := make(chan int, 10)
	results := make(chan int, 10)
	var wgw sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wgw.Add(1)
		go worker(id, jobs, results, &wgw)
	}
	for n := 1; n <= 6; n++ {
		jobs <- n
	}
	close(jobs) // tanda: tidak ada pekerjaan lagi
	go func() {
		wgw.Wait()
		close(results)
	}()
	var keluar []int
	for r := range results {
		keluar = append(keluar, r)
	}
	slices.Sort(keluar) // urutan selesai tidak pasti, jadi diurutkan untuk dicetak
	fmt.Println("  hasil:", keluar)

	fmt.Println("\n== 7. select, timeout, dan default ==")
	lambat := make(chan string)
	go func() {
		time.Sleep(100 * time.Millisecond)
		lambat <- "akhirnya selesai"
	}()
	select {
	case pesan := <-lambat:
		fmt.Println(" ", pesan)
	case <-time.After(20 * time.Millisecond):
		fmt.Println("  timeout: terlalu lama menunggu")
	}

	kosong := make(chan int)
	select {
	case v := <-kosong:
		fmt.Println("  dapat", v)
	default: // tidak menunggu
		fmt.Println("  belum ada data, lanjut")
	}

	fmt.Println("\n== 8. context: batalkan dan timeout ==")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	err := tunggu(ctx, 500*time.Millisecond)
	fmt.Println("  timeout :", err)

	ctx2, cancel2 := context.WithCancel(context.Background())
	selesai := make(chan error)
	go func() {
		selesai <- tunggu(ctx2, 5*time.Second) // goroutine "lama"
	}()
	cancel2() // batalkan dari luar
	fmt.Println("  dibatalkan:", <-selesai)
	fmt.Println("  tepat waktu:", tunggu(context.Background(), 5*time.Millisecond))
}
