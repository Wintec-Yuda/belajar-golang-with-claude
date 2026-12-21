package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

// serve menjalankan server sampai ctx dibatalkan (Ctrl+C / SIGTERM), lalu mematikannya
// dengan SOPAN (graceful): berhenti menerima koneksi baru, tetapi request yang sedang
// berjalan diberi waktu (maksimal `batas`) untuk selesai.
//
// Ini kasus nyata untuk goroutine + channel + select + context sekaligus.
func serve(ctx context.Context, srv *http.Server, ln net.Listener, batas time.Duration, saatMati func()) error {
	// BARU: channel untuk menerima hasil dari goroutine. Buffer 1 supaya goroutine
	// bisa mengirim lalu selesai walau tidak ada yang menunggu (tidak "bocor").
	errCh := make(chan error, 1)

	// BARU: `go` menjalankan function ini di goroutine sendiri. Serve memblokir
	// (menunggu koneksi tanpa henti), jadi harus di goroutine lain agar kita bisa
	// sekaligus menunggu sinyal berhenti.
	go func() {
		err := srv.Serve(ln)
		// Setelah Shutdown, Serve SELALU mengembalikan ErrServerClosed. Itu normal, bukan error.
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	// BARU: select menunggu SALAH SATU dari dua kejadian, mana yang duluan:
	select {
	case err := <-errCh: // server mati sendiri (misalnya port bentrok)
		return err
	case <-ctx.Done(): // sinyal berhenti diterima
	}

	log.Println("sinyal berhenti diterima, mematikan server dengan sopan...")
	if saatMati != nil {
		saatMati() // mis. tandai "tidak siap" agar load balancer berhenti mengirim request
	}

	// PENTING: context batas waktu dibuat dari context.Background(), BUKAN dari ctx.
	// ctx sudah dibatalkan; context turunannya langsung batal juga, dan Shutdown
	// akan langsung menyerah tanpa menunggu siapa pun.
	henti, batal := context.WithTimeout(context.Background(), batas)
	defer batal()

	// BARU: Shutdown menutup listener lalu menunggu request aktif selesai (atau henti habis).
	if err := srv.Shutdown(henti); err != nil {
		srv.Close() // waktu habis: putuskan paksa sisa koneksi
		return fmt.Errorf("graceful shutdown tidak selesai dalam %s: %w", batas, err)
	}
	log.Println("server berhenti dengan bersih")
	return <-errCh
}
