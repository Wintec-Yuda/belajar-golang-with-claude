package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	kosongkan := func(t *testing.T) {
		for _, k := range []string{"PORT", "DATABASE_URL", "DB_MAX_CONNS", "REQUEST_TIMEOUT", "SHUTDOWN_TIMEOUT", "LOG_LEVEL"} {
			t.Setenv(k, "")
		}
	}

	t.Run("nilai bawaan", func(t *testing.T) {
		kosongkan(t)
		t.Setenv("DATABASE_URL", "postgres://x")
		c, err := Load()
		if err != nil || c.Port != 8080 || c.DBMaxConns != 10 {
			t.Fatalf("c = %+v, err = %v", c, err)
		}
	})

	t.Run("semua masalah dilaporkan", func(t *testing.T) {
		kosongkan(t)
		t.Setenv("PORT", "abc")
		t.Setenv("LOG_LEVEL", "berisik")
		_, err := Load()
		if err == nil {
			t.Fatal("ingin error")
		}
		for _, want := range []string{"PORT", "LOG_LEVEL", "DATABASE_URL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error tidak menyebut %s: %v", want, err)
			}
		}
	})
}
