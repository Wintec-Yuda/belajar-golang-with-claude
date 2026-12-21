package todo

import (
	"context"
	"strings"
	"unicode/utf8"
)

const (
	maksJudul     = 100
	LimitBawaan   = 20
	limitMaksimal = 100
)

// Repository didefinisikan di sisi pemakai (Service).
type Repository interface {
	List(ctx context.Context, p ListParams) ([]Todo, error)
	Get(ctx context.Context, id int64) (Todo, error)
	Create(ctx context.Context, judul string) (Todo, error)
	Update(ctx context.Context, id int64, in PatchInput) (Todo, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// List selalu dibatasi: tanpa batas, tabel besar akan menghabiskan memori.
// Mengambil satu baris ekstra untuk tahu apakah masih ada halaman berikutnya.
func (s *Service) List(ctx context.Context, p ListParams) (items []Todo, hasMore bool, err error) {
	errs := map[string]string{}
	if p.Limit < 1 || p.Limit > limitMaksimal {
		errs["limit"] = "harus 1 sampai 100"
	}
	if p.Offset < 0 {
		errs["offset"] = "tidak boleh negatif"
	}
	if len(errs) > 0 {
		return nil, false, &ValidationError{errs}
	}

	limit := p.Limit
	p.Limit++
	items, err = s.repo.List(ctx, p)
	if err != nil {
		return nil, false, err
	}
	if len(items) > limit {
		return items[:limit], true, nil
	}
	return items, false, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Todo, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Todo, error) {
	judul, msg := periksaJudul(in.Judul)
	if msg != "" {
		return Todo{}, &ValidationError{map[string]string{"judul": msg}}
	}
	return s.repo.Create(ctx, judul)
}

func (s *Service) Replace(ctx context.Context, id int64, in ReplaceInput) (Todo, error) {
	errs := map[string]string{}
	if in.Judul == nil {
		errs["judul"] = "wajib diisi"
	}
	if in.Selesai == nil {
		errs["selesai"] = "wajib diisi"
	}
	if len(errs) > 0 {
		return Todo{}, &ValidationError{errs}
	}
	return s.Patch(ctx, id, PatchInput(in))
}

func (s *Service) Patch(ctx context.Context, id int64, in PatchInput) (Todo, error) {
	if in.Judul == nil && in.Selesai == nil {
		return Todo{}, &ValidationError{map[string]string{"body": "kirim minimal satu field"}}
	}
	if in.Judul != nil {
		judul, msg := periksaJudul(*in.Judul)
		if msg != "" {
			return Todo{}, &ValidationError{map[string]string{"judul": msg}}
		}
		in.Judul = &judul
	}
	return s.repo.Update(ctx, id, in)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func periksaJudul(v string) (string, string) {
	v = strings.TrimSpace(v)
	switch {
	case v == "":
		return v, "wajib diisi"
	case utf8.RuneCountInString(v) > maksJudul:
		return v, "maksimal 100 karakter"
	}
	return v, ""
}
