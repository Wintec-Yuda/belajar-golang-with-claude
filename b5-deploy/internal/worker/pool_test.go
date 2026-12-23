package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var diam = slog.New(slog.NewTextHandler(io.Discard, nil))

func tugas(f func()) Job {
	return Job{Name: "uji", Run: func(context.Context) error { f(); return nil }}
}

func TestSemuaTugasSelesaiSebelumShutdownKembali(t *testing.T) {
	p := New(3, 100, time.Second, diam)
	var n atomic.Int32
	for range 50 {
		if err := p.Submit(tugas(func() { n.Add(1) })); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Shutdown(context.Background()); err != nil || n.Load() != 50 {
		t.Fatalf("n = %d, err = %v", n.Load(), err)
	}
	if err := p.Submit(tugas(func() {})); !errors.Is(err, ErrSudahTutup) {
		t.Errorf("submit setelah tutup: %v", err)
	}
}

func TestAntreanPenuhTidakMemblokir(t *testing.T) {
	p := New(1, 1, time.Second, diam)
	jalan, lepas := make(chan struct{}), make(chan struct{})
	p.Submit(tugas(func() { close(jalan); <-lepas })) // menyibukkan satu-satunya pekerja
	<-jalan
	p.Submit(tugas(func() {})) // mengisi satu tempat antrean

	if err := p.Submit(tugas(func() {})); !errors.Is(err, ErrAntreanPenuh) {
		t.Errorf("err = %v, ingin ErrAntreanPenuh", err)
	}
	close(lepas)
	p.Shutdown(context.Background())
}

func TestPanicTidakMematikanPekerja(t *testing.T) {
	p := New(1, 10, time.Second, diam)
	var lanjut atomic.Bool
	p.Submit(tugas(func() { panic("boom") }))
	p.Submit(tugas(func() { lanjut.Store(true) }))
	p.Shutdown(context.Background())
	if !lanjut.Load() {
		t.Error("tugas setelah panic tidak dikerjakan")
	}
}

func TestShutdownMelewatiBatasMembatalkanTugas(t *testing.T) {
	p := New(1, 1, time.Minute, diam)
	batal := make(chan struct{})
	p.Submit(Job{Name: "lama", Run: func(ctx context.Context) error {
		<-ctx.Done()
		close(batal)
		return ctx.Err()
	}})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
	select {
	case <-batal:
	case <-time.After(time.Second):
		t.Error("tugas tidak dibatalkan")
	}
}

// Bermakna dengan -race: submit dan shutdown bersamaan tidak boleh panic atau race.
func TestSubmitBersamaanDenganShutdown(t *testing.T) {
	p := New(2, 5, time.Second, diam)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { p.Submit(tugas(func() {})) })
	}
	p.Shutdown(context.Background())
	wg.Wait()
}
