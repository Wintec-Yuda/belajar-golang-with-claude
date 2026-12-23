package httpx

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Serve berjalan sampai ctx dibatalkan, lalu mematikan server dengan sopan.
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, timeout time.Duration, onShutdown func()) error {
	errCh := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	if onShutdown != nil {
		onShutdown()
	}
	// Dari Background(), bukan ctx: ctx sudah dibatalkan.
	stopCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(stopCtx); err != nil {
		srv.Close()
		return fmt.Errorf("shutdown melewati %s: %w", timeout, err)
	}
	return <-errCh
}
