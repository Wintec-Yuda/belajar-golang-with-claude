package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const rahasia = "rahasia-khusus-test-minimal-32-byte!!"

type fakeRepo map[string]User

type fakeMailer struct{ terkirim []string }

func (f *fakeMailer) SendWelcome(_ int64, email string) { f.terkirim = append(f.terkirim, email) }

func (f fakeRepo) Create(_ context.Context, email, hash string) (User, error) {
	if _, ada := f[email]; ada {
		return User{}, ErrEmailDipakai
	}
	u := User{ID: int64(len(f) + 1), Email: email, PasswordHash: hash}
	f[email] = u
	return u, nil
}
func (f fakeRepo) ByEmail(_ context.Context, email string) (User, error) {
	if u, ada := f[email]; ada {
		return u, nil
	}
	return User{}, ErrUserTidakAda
}
func (f fakeRepo) ByID(_ context.Context, id int64) (User, error) {
	for _, u := range f {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrUserTidakAda
}

func serverUji(t *testing.T) *http.ServeMux {
	t.Helper()
	svc, err := NewService(fakeRepo{}, bcrypt.MinCost, &fakeMailer{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewHandler(svc, NewTokens(rahasia, time.Hour), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux, func(next http.HandlerFunc) http.HandlerFunc { return next }) // tanpa batas di test ini
	return mux
}

func kirim(mux *http.ServeMux, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAlurRegisterLoginMe(t *testing.T) {
	mux := serverUji(t)
	const akun = `{"email":" Budi@Contoh.com ","password":"rahasia123"}`

	rec := kirim(mux, "POST", "/v1/auth/register", "", akun)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"budi@contoh.com"`) {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	if body := rec.Body.String(); strings.Contains(body, "password") || strings.Contains(body, "$2a$") {
		t.Fatalf("hash bocor ke klien: %s", body)
	}
	if rec := kirim(mux, "POST", "/v1/auth/register", "", akun); rec.Code != 409 {
		t.Errorf("email dobel: %d", rec.Code)
	}

	rec = kirim(mux, "POST", "/v1/auth/login", "", akun)
	if rec.Code != 200 {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	_, sisa, _ := strings.Cut(rec.Body.String(), `"access_token":"`)
	token, _, _ := strings.Cut(sisa, `"`)

	if rec := kirim(mux, "GET", "/v1/me", token, ""); rec.Code != 200 {
		t.Errorf("me: %d %s", rec.Code, rec.Body)
	}
	if rec := kirim(mux, "GET", "/v1/me", "", ""); rec.Code != 401 {
		t.Errorf("me tanpa token: %d", rec.Code)
	}
}

func TestLoginSalah_PesanSama(t *testing.T) {
	mux := serverUji(t)
	kirim(mux, "POST", "/v1/auth/register", "", `{"email":"a@b.com","password":"rahasia123"}`)

	salahPassword := kirim(mux, "POST", "/v1/auth/login", "", `{"email":"a@b.com","password":"salahsalah"}`)
	takAdaEmail := kirim(mux, "POST", "/v1/auth/login", "", `{"email":"x@b.com","password":"rahasia123"}`)

	if salahPassword.Code != 401 || takAdaEmail.Code != 401 || salahPassword.Body.String() != takAdaEmail.Body.String() {
		t.Errorf("harus identik: %s | %s", salahPassword.Body, takAdaEmail.Body)
	}
}

func TestRegisterValidasi(t *testing.T) {
	svc, err := NewService(fakeRepo{}, bcrypt.MinCost, &fakeMailer{})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []struct{ email, password string }{
		{"bukan-email", "rahasia123"},
		{"Budi <budi@b.com>", "rahasia123"},
		{"a@b.com", "pendek"},
		{"a@b.com", strings.Repeat("a", 73)},
	} {
		var ve *ValidationError
		if _, err := svc.Register(context.Background(), k.email, k.password); !errors.As(err, &ve) {
			t.Errorf("%q/%d byte: %v", k.email, len(k.password), err)
		}
	}
}

func TestTokenDitolak(t *testing.T) {
	tokens := NewTokens(rahasia, time.Hour)
	buat := func(m jwt.SigningMethod, key any, c jwt.RegisteredClaims) string {
		s, err := jwt.NewWithClaims(m, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	sah := jwt.RegisteredClaims{Subject: "1", Issuer: penerbit, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
	lewat, tanpaExp := sah, sah
	lewat.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	tanpaExp.ExpiresAt = nil

	for nama, token := range map[string]string{
		"sampah":          "abc.def.ghi",
		"secret lain":     buat(jwt.SigningMethodHS256, []byte("secret-orang-lain-yang-juga-panjang!!"), sah),
		"kedaluwarsa":     buat(jwt.SigningMethodHS256, []byte(rahasia), lewat),
		"tanpa exp":       buat(jwt.SigningMethodHS256, []byte(rahasia), tanpaExp),
		"algoritma none":  buat(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, sah),
		"algoritma HS512": buat(jwt.SigningMethodHS512, []byte(rahasia), sah),
	} {
		if _, err := tokens.Parse(token); !errors.Is(err, ErrTokenTidakValid) {
			t.Errorf("%s: diterima! err = %v", nama, err)
		}
	}
	if id, err := tokens.Parse(buat(jwt.SigningMethodHS256, []byte(rahasia), sah)); err != nil || id != 1 {
		t.Errorf("token sah ditolak: %d %v", id, err)
	}
}

func TestRegister_EmailHanyaSaatBerhasil(t *testing.T) {
	mailer := &fakeMailer{}
	svc, err := NewService(fakeRepo{}, bcrypt.MinCost, mailer)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	svc.Register(ctx, "a@b.com", "rahasia123") // berhasil
	svc.Register(ctx, "a@b.com", "rahasia123") // dobel: gagal
	svc.Register(ctx, "c@b.com", "pendek")     // tidak valid: gagal

	if len(mailer.terkirim) != 1 || mailer.terkirim[0] != "a@b.com" {
		t.Errorf("terkirim = %v", mailer.terkirim)
	}
}

// Route yang bisa dipakai menebak password WAJIB dibungkus pembatas.
func TestLoginDanRegisterDibatasi(t *testing.T) {
	// pembatas palsu yang selalu menolak
	tolak := func(http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) }
	}
	mux := http.NewServeMux()
	NewHandler(nil, NewTokens(rahasia, time.Hour), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux, tolak)

	for _, path := range []string{"/v1/auth/register", "/v1/auth/login"} {
		if rec := kirim(mux, "POST", path, "", `{}`); rec.Code != 429 {
			t.Errorf("%s tidak dibatasi: %d", path, rec.Code)
		}
	}
}
