package todo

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

	"belajar-golang/b3-worker/internal/auth"
)

type fakeRepo struct {
	items []Todo
	err   error // kalau diisi, semua operasi gagal dengan error ini

	terakhir ListParams
}

func (f *fakeRepo) List(_ context.Context, _ int64, p ListParams) ([]Todo, int64, error) {
	f.terakhir = p // dicatat untuk memeriksa apa yang diterima repository
	return f.items[:min(len(f.items), p.Limit)], int64(len(f.items)), f.err
}
func (f *fakeRepo) Get(_ context.Context, _, id int64) (Todo, error) {
	if f.err != nil {
		return Todo{}, f.err
	}
	for _, t := range f.items {
		if t.ID == id {
			return t, nil
		}
	}
	return Todo{}, ErrNotFound
}
func (f *fakeRepo) Create(_ context.Context, _ int64, judul string) (Todo, error) {
	return Todo{ID: 9, Judul: judul}, f.err
}
func (f *fakeRepo) Update(ctx context.Context, u, id int64, _ PatchInput) (Todo, error) {
	return f.Get(ctx, u, id)
}
func (f *fakeRepo) Delete(ctx context.Context, u, id int64) error {
	_, err := f.Get(ctx, u, id)
	return err
}

var tokens = auth.NewTokens("rahasia-khusus-test-minimal-32-byte!!", time.Hour)

func kirim(repo Repository, method, path, contentType, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewHandler(NewService(repo), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux, auth.Require(tokens))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	token, _ := tokens.Issue(1)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler(t *testing.T) {
	const js = "application/json"
	repo := &fakeRepo{items: []Todo{{ID: 1, Judul: "a"}, {ID: 2, Judul: "b"}}}

	kasus := []struct {
		nama, method, path, ct, body string
		status                       int
		memuat                       string
	}{
		{"list ada halaman berikut", "GET", "/v1/todos?limit=1", "", "", 200, `"has_more":true`},
		{"list halaman terakhir", "GET", "/v1/todos?limit=2", "", "", 200, `"has_more":false`},
		{"limit terlalu besar", "GET", "/v1/todos?limit=101", "", "", 400, `"limit"`},
		{"limit bukan angka", "GET", "/v1/todos?limit=x", "", "", 400, `"limit"`},
		{"offset negatif", "GET", "/v1/todos?offset=-1", "", "", 400, `"offset"`},
		{"selesai salah", "GET", "/v1/todos?selesai=ya", "", "", 400, `"selesai"`},
		{"total di meta", "GET", "/v1/todos?limit=1", "", "", 200, `"total":2`},
		{"sort tidak dikenal", "GET", "/v1/todos?sort=password_hash", "", "", 400, `"sort"`},
		{"sort berisi SQL", "GET", "/v1/todos?sort=id%3BDROP+TABLE+b3_todos", "", "", 400, `"sort"`},
		{"q terlalu panjang", "GET", "/v1/todos?q=" + strings.Repeat("a", 101), "", "", 400, `"q"`},
		{"get ada", "GET", "/v1/todos/1", "", "", 200, `"judul":"a"`},
		{"get tidak ada", "GET", "/v1/todos/99", "", "", 404, "not_found"},
		{"id nol", "GET", "/v1/todos/0", "", "", 400, "invalid_id"},
		{"id raksasa (temuan A9)", "GET", "/v1/todos/99999999999999999999", "", "", 400, "invalid_id"},
		{"create", "POST", "/v1/todos", js, `{"judul":"  baru  "}`, 201, `"judul":"baru"`},
		{"judul kosong", "POST", "/v1/todos", js, `{"judul":" "}`, 400, "validation_failed"},
		{"field tak dikenal", "POST", "/v1/todos", js, `{"judl":"x"}`, 400, "invalid_json"},
		{"dua nilai JSON", "POST", "/v1/todos", js, `{"judul":"x"}{}`, 400, "invalid_json"},
		{"tanpa content-type", "POST", "/v1/todos", "", `{"judul":"x"}`, 415, "unsupported_media_type"},
		{"body terlalu besar", "POST", "/v1/todos", js, `{"judul":"` + strings.Repeat("a", 2<<20) + `"}`, 413, "body_too_large"},
		{"put wajib lengkap", "PUT", "/v1/todos/1", js, `{"judul":"x"}`, 400, `"selesai"`},
		{"put lengkap", "PUT", "/v1/todos/1", js, `{"judul":"x","selesai":false}`, 200, `"data"`},
		{"patch satu field", "PATCH", "/v1/todos/1", js, `{"selesai":true}`, 200, `"data"`},
		{"patch kosong", "PATCH", "/v1/todos/1", js, `{}`, 400, "validation_failed"},
		{"delete ada", "DELETE", "/v1/todos/1", "", "", 204, ""},
		{"delete tidak ada", "DELETE", "/v1/todos/99", "", "", 404, "not_found"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			rec := kirim(repo, k.method, k.path, k.ct, k.body)
			if rec.Code != k.status || !strings.Contains(rec.Body.String(), k.memuat) {
				t.Errorf("status = %d, body = %.200s; ingin %d memuat %q", rec.Code, rec.Body, k.status, k.memuat)
			}
		})
	}
}

func TestHandler_ErrorInternalTidakBocor(t *testing.T) {
	rec := kirim(&fakeRepo{err: errors.New("password=rahasia host=db")}, "GET", "/v1/todos/1", "", "")

	if rec.Code != 500 || strings.Contains(rec.Body.String(), "rahasia") {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestHandler_Timeout503(t *testing.T) {
	rec := kirim(&fakeRepo{err: context.DeadlineExceeded}, "GET", "/v1/todos/1", "", "")

	if rec.Code != 503 {
		t.Errorf("status = %d, ingin 503", rec.Code)
	}
}

func TestHandler_SemuaRouteButuhLogin(t *testing.T) {
	mux := http.NewServeMux()
	// repo nil: kalau ada route yang lolos tanpa token, test ini panic.
	NewHandler(NewService(nil), slog.New(slog.NewTextHandler(io.Discard, nil))).Register(mux, auth.Require(tokens))

	for _, rute := range []string{"GET /v1/todos", "POST /v1/todos", "GET /v1/todos/1", "PUT /v1/todos/1", "PATCH /v1/todos/1", "DELETE /v1/todos/1"} {
		method, path, _ := strings.Cut(rute, " ")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != 401 {
			t.Errorf("%s: status = %d, ingin 401", rute, rec.Code)
		}
	}
}

func TestHandler_ParameterSampaiKeRepository(t *testing.T) {
	repo := &fakeRepo{}
	kirim(repo, "GET", "/v1/todos?sort=-judul&q=+go+&selesai=true&limit=5&offset=10", "", "")

	p := repo.terakhir
	if p.Sort != "judul" || !p.Desc || p.Q != "go" || p.Limit != 5 || p.Offset != 10 || p.Selesai == nil || !*p.Selesai {
		t.Errorf("params = %+v", p)
	}
	kirim(repo, "GET", "/v1/todos", "", "")
	if p := repo.terakhir; p.Sort != "id" || p.Desc {
		t.Errorf("urutan bawaan = %+v", p)
	}
}
