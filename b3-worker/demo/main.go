// Demo paling kecil: antrean (channel) + 2 pekerja (goroutine).
// Jalankan: make run p=b3-worker/demo
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	mulai := time.Now()
	cap := func(format string, a ...any) { // cetak dengan waktu sejak mulai
		fmt.Printf("%4.1fs  "+format+"\n", append([]any{time.Since(mulai).Seconds()}, a...)...)
	}

	antrean := make(chan string, 10) // channel = antrean, muat 10
	var wg sync.WaitGroup

	// Nyalakan 2 pekerja. Keduanya mengambil dari antrean YANG SAMA.
	for id := 1; id <= 2; id++ {
		wg.Go(func() { // = wg.Add(1) + go + defer wg.Done()
			for tugas := range antrean { // menunggu tugas; berhenti saat channel ditutup & kosong
				cap("pekerja %d mulai   %s", id, tugas)
				time.Sleep(time.Second) // pura-pura kirim email
				cap("pekerja %d selesai %s", id, tugas)
			}
			cap("pekerja %d pulang", id)
		})
	}

	for i := 1; i <= 5; i++ {
		antrean <- fmt.Sprintf("email-%d", i) // taruh ke antrean, TIDAK menunggu dikerjakan
	}
	cap("semua tugas sudah masuk antrean")

	close(antrean) // tidak ada tugas baru
	wg.Wait()      // tunggu semua pekerja pulang
	cap("selesai")
}
