// Demo paling kecil: token bucket. Jalankan: make run p=b4-limit/demo
package main

import (
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	// Ember berisi maksimal 3 token, diisi ulang 1 token per detik.
	// Tiap request mengambil 1 token. Ember kosong = ditolak.
	ember := rate.NewLimiter(1, 3)

	coba := func(n int) {
		for i := 1; i <= n; i++ {
			if ember.Allow() {
				fmt.Printf("  request %d: boleh\n", i)
			} else {
				fmt.Printf("  request %d: DITOLAK\n", i)
			}
		}
	}

	fmt.Println("5 request sekaligus:")
	coba(5)

	fmt.Println("tunggu 2 detik, ember terisi 2 token:")
	time.Sleep(2 * time.Second)
	coba(3)
}
