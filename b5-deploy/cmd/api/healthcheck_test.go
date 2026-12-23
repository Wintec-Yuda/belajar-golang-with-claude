package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthcheck(t *testing.T) {
	for _, k := range []struct {
		status int
		sehat  bool
	}{{200, true}, {503, false}} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(k.status) }))
		if err := healthcheck(s.URL); (err == nil) != k.sehat {
			t.Errorf("status %d: err = %v", k.status, err)
		}
		s.Close()
	}
}
