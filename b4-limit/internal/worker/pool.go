// Package worker: sekumpulan goroutine tetap yang mengerjakan tugas dari sebuah antrean.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

var (
	ErrAntreanPenuh = errors.New("antrean penuh")
	ErrSudahTutup   = errors.New("worker pool sudah ditutup")
)

type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

type Pool struct {
	jobs    chan Job
	wg      sync.WaitGroup
	mu      sync.Mutex // menjaga closed: mengirim ke channel yang sudah ditutup = panic
	closed  bool
	ctx     context.Context
	cancel  context.CancelFunc
	timeout time.Duration
	log     *slog.Logger
}

// New menyalakan sejumlah TETAP pekerja. Jumlahnya dibatasi dengan sengaja:
// `go kirim()` per request tanpa batas bisa membanjiri server dan layanan email.
func New(workers, queueSize int, jobTimeout time.Duration, log *slog.Logger) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{jobs: make(chan Job, queueSize), ctx: ctx, cancel: cancel, timeout: jobTimeout, log: log}
	for range workers {
		p.wg.Go(func() {
			for job := range p.jobs { // berhenti saat channel ditutup DAN sudah kosong
				p.run(job)
			}
		})
	}
	return p
}

// Submit memasukkan tugas TANPA menunggu. Antrean penuh = error, bukan macet.
func (p *Pool) Submit(job Job) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrSudahTutup
	}
	select {
	case p.jobs <- job:
		return nil
	default: // dijalankan kalau channel penuh
		return ErrAntreanPenuh
	}
}

func (p *Pool) run(job Job) {
	// Tugas berjalan di luar request HTTP, jadi middleware Recover tidak melindunginya.
	// Tanpa recover ini, satu panic MEMATIKAN seluruh server.
	defer func() {
		if r := recover(); r != nil {
			p.log.Error("job panic", "job", job.Name, "panic", r, "stack", string(debug.Stack()))
		}
	}()
	// Context sendiri, BUKAN r.Context(): context request batal begitu response terkirim.
	ctx, cancel := context.WithTimeout(p.ctx, p.timeout)
	defer cancel()
	if err := job.Run(ctx); err != nil {
		p.log.Error("job gagal", "job", job.Name, "error", err)
	}
}

// Shutdown menolak tugas baru, lalu menunggu antrean habis. Jika ctx habis duluan,
// tugas yang masih berjalan dibatalkan.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.jobs)
	}
	p.mu.Unlock()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.cancel()
		return nil
	case <-ctx.Done():
		p.cancel()
		return ctx.Err()
	}
}
