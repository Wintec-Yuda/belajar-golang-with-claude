package main

import (
	"fmt"
	"net/http"
	"time"
)

// healthcheck memanggil /readyz milik server ini. nil = sehat.
// Dijalankan Docker lewat `/api healthcheck`.
func healthcheck(url string) error {
	res, err := (&http.Client{Timeout: 2 * time.Second}).Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("belum siap: status %d", res.StatusCode)
	}
	return nil
}
