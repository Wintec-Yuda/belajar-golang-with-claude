package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// mulaiServer menyalakan server uji di port acak (127.0.0.1:0 = "pilihkan port kosong").
// Mengembalikan alamat, fungsi stop (mensimulasikan Ctrl+C), dan channel hasil serve().
func mulaiServer(t *testing.T, h http.Handler, batas time.Duration, saatMati func()) (alamat string, stop func(), hasil <-chan error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)

	out := make(chan error, 1)
	go func() { out <- serve(ctx, &http.Server{Handler: h}, ln, batas, saatMati) }()
	return "http://" + ln.Addr().String(), stop, out
}

// Inti graceful shutdown: request yang SUDAH masuk tetap dijawab walau sinyal berhenti datang.
func TestServe_RequestAktifDiselesaikan(t *testing.T) {
	// BARU: channel sebagai "tanda": handler memberi tahu test bahwa ia sudah mulai bekerja.
	// Lebih andal daripada time.Sleep karena tidak bergantung pada tebakan waktu.
	masuk := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(masuk)
		time.Sleep(300 * time.Millisecond) // pekerjaan yang masih berjalan saat sinyal datang
		io.WriteString(w, "selesai")
	})
	alamat, stop, hasil := mulaiServer(t, h, 2*time.Second, nil)

	// Kirim request di goroutine lain, tampung jawabannya lewat channel.
	jawaban := make(chan string, 1)
	go func() {
		resp, err := http.Get(alamat)
		if err != nil {
			jawaban <- "ERROR: " + err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		jawaban <- string(b)
	}()

	<-masuk // tunggu sampai handler benar-benar sedang bekerja
	stop()  // simulasi Ctrl+C

	if got := <-jawaban; got != "selesai" {
		t.Errorf("jawaban = %q, ingin \"selesai\" (request aktif tidak boleh diputus)", got)
	}
	if err := <-hasil; err != nil {
		t.Errorf("serve mengembalikan %v, ingin nil", err)
	}
	// Setelah mati, koneksi baru harus ditolak.
	if _, err := http.Get(alamat); err == nil {
		t.Error("server masih menerima koneksi setelah shutdown")
	}
}

// Kalau request tidak kunjung selesai, shutdown tidak boleh menunggu selamanya.
func TestServe_BatasWaktuHabis(t *testing.T) {
	masuk := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(masuk)
		select { // macet "selamanya", kecuali koneksinya diputus paksa
		case <-time.After(10 * time.Second):
		case <-r.Context().Done():
		}
	})
	alamat, stop, hasil := mulaiServer(t, h, 150*time.Millisecond, nil)
	go http.Get(alamat)
	<-masuk

	mulai := time.Now()
	stop()
	err := <-hasil

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, ingin DeadlineExceeded", err)
	}
	if lama := time.Since(mulai); lama > 2*time.Second {
		t.Errorf("shutdown memakan %s, seharusnya sekitar batas 150ms", lama)
	}
}

func TestServe_MemanggilSaatMati(t *testing.T) {
	dipanggil := make(chan struct{}, 1)
	_, stop, hasil := mulaiServer(t, http.NotFoundHandler(), time.Second, func() { dipanggil <- struct{}{} })

	stop()
	<-hasil

	select {
	case <-dipanggil:
	default:
		t.Error("callback saatMati tidak dipanggil")
	}
}
