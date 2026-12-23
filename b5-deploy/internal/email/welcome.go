// Package email: pengiriman email (di sini disimulasikan) lewat worker pool.
package email

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"belajar-golang/b5-deploy/internal/worker"
)

type Sender interface {
	Send(ctx context.Context, to, subject string) error
}

// LogSender pura-pura mengirim email: menunggu Delay lalu sukses.
type LogSender struct{ Delay time.Duration }

func (s LogSender) Send(ctx context.Context, _, _ string) error {
	select {
	case <-time.After(s.Delay):
		return nil
	case <-ctx.Done(): // batas waktu habis atau server memaksa berhenti
		return ctx.Err()
	}
}

type Welcome struct {
	pool   *worker.Pool
	sender Sender
	log    *slog.Logger
}

func NewWelcome(pool *worker.Pool, sender Sender, log *slog.Logger) *Welcome {
	return &Welcome{pool: pool, sender: sender, log: log}
}

// SendWelcome hanya MENITIPKAN tugas lalu langsung kembali.
// Gagal menitipkan tidak menggagalkan pendaftaran: akunnya sudah tersimpan.
func (w *Welcome) SendWelcome(userID int64, to string) {
	err := w.pool.Submit(worker.Job{
		Name: fmt.Sprintf("welcome user %d", userID),
		Run: func(ctx context.Context) error {
			if err := w.sender.Send(ctx, to, "Selamat datang"); err != nil {
				return err
			}
			w.log.Info("email terkirim", "user_id", userID) // alamat email tidak dicatat
			return nil
		},
	})
	if err != nil {
		w.log.Warn("email tidak diantrekan", "user_id", userID, "error", err)
	}
}
