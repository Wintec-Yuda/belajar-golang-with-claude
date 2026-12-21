package config

import (
	"strings"
	"testing"
	"time"
)

// BARU: t.Setenv mengatur environment hanya selama test ini, lalu mengembalikannya sendiri.
// Karena itu test yang memakainya tidak boleh paralel.
func atur(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{"PORT", "STORE", "DATABASE_URL", "SHUTDOWN_TIMEOUT"} {
		t.Setenv(k, "") // kosongkan dulu supaya tidak terpengaruh environment mesin ini
	}
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestLoad_Bawaan(t *testing.T) {
	atur(t, map[string]string{"DATABASE_URL": "postgres://x"})

	c, err := Load()

	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.Store != "postgres" || c.ShutdownTimeout != 10*time.Second {
		t.Errorf("bawaan salah: %+v", c)
	}
}

func TestLoad_DariEnvironment(t *testing.T) {
	atur(t, map[string]string{
		"PORT": "9090", "STORE": "memory", "SHUTDOWN_TIMEOUT": "500ms",
	})

	c, err := Load()

	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "9090" || c.Store != "memory" || c.ShutdownTimeout != 500*time.Millisecond {
		t.Errorf("hasil: %+v", c)
	}
}

func TestLoad_Gagal(t *testing.T) {
	kasus := []struct {
		nama string
		env  map[string]string
		want string // potongan pesan error yang harus ada
	}{
		{"database wajib untuk postgres", map[string]string{}, "DATABASE_URL wajib"},
		{"port bukan angka", map[string]string{"PORT": "abc", "STORE": "memory"}, "PORT"},
		{"port di luar rentang", map[string]string{"PORT": "70000", "STORE": "memory"}, "PORT"},
		{"store tidak dikenal", map[string]string{"STORE": "mysql"}, "STORE"},
		{"timeout tidak valid", map[string]string{"STORE": "memory", "SHUTDOWN_TIMEOUT": "10"}, "SHUTDOWN_TIMEOUT"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			atur(t, k.env)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), k.want) {
				t.Errorf("err = %v, ingin memuat %q", err, k.want)
			}
		})
	}
}

func TestLoad_MelaporkanSemuaMasalahSekaligus(t *testing.T) {
	atur(t, map[string]string{"PORT": "abc", "STORE": "mysql"})

	_, err := Load()

	if err == nil || !strings.Contains(err.Error(), "PORT") || !strings.Contains(err.Error(), "STORE") {
		t.Errorf("ingin kedua masalah dilaporkan, dapat: %v", err)
	}
}
