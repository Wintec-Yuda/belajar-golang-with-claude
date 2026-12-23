package httpx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var diam = slog.New(slog.NewTextHandler(io.Discard, nil))

func jalankan(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestRecover(t *testing.T) {
	h := Recover(diam)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("x") }))
	if rec := jalankan(h, "GET", "/"); rec.Code != 500 {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestRouter(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /a/{id}", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.PathValue("id"))
	})
	h := Router(mux)

	if rec := jalankan(h, "GET", "/a/7"); rec.Body.String() != "7" {
		t.Errorf("PathValue = %q", rec.Body)
	}
	if rec := jalankan(h, "GET", "/x"); rec.Code != 404 || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("404: %d %s", rec.Code, rec.Header())
	}
	if rec := jalankan(h, "POST", "/a/7"); rec.Code != 405 || rec.Header().Get("Allow") == "" {
		t.Errorf("405: %d %s", rec.Code, rec.Header())
	}
}

func TestTimeout(t *testing.T) {
	var err error
	h := Timeout(10 * time.Millisecond)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		err = r.Context().Err()
	}))
	jalankan(h, "GET", "/")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
}

func TestServe_RequestAktifDiselesaikan(t *testing.T) {
	masuk := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(masuk)
		time.Sleep(200 * time.Millisecond)
		io.WriteString(w, "selesai")
	})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	hasil := make(chan error, 1)
	go func() { hasil <- Serve(ctx, srv, ln, 2*time.Second, nil) }()

	jawaban := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			jawaban <- err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		jawaban <- string(b)
	}()
	<-masuk
	stop()

	if got := <-jawaban; got != "selesai" {
		t.Errorf("jawaban = %q", got)
	}
	if err := <-hasil; err != nil {
		t.Errorf("serve: %v", err)
	}
}
