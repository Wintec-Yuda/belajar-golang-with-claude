package todo

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"belajar-golang/b5-deploy/internal/auth"
	"belajar-golang/b5-deploy/internal/httpx"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler { return &Handler{svc: svc, log: log} }

// Register memasang route. BARU: protect = middleware login, dipasang ke SEMUA route todo.
func (h *Handler) Register(mux *http.ServeMux, protect func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /v1/todos", protect(h.list))
	mux.HandleFunc("POST /v1/todos", protect(h.create))
	mux.HandleFunc("GET /v1/todos/{id}", protect(h.get))
	mux.HandleFunc("PUT /v1/todos/{id}", protect(h.replace))
	mux.HandleFunc("PATCH /v1/todos/{id}", protect(h.patch))
	mux.HandleFunc("DELETE /v1/todos/{id}", protect(h.delete))
}

// BARU: pemilik diambil dari token yang sudah diperiksa, TIDAK PERNAH dari body atau URL.
func pemilik(ctx context.Context) int64 {
	id, _ := auth.UserID(ctx)
	return id
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := ListParams{Limit: LimitBawaan, Q: q.Get("q")}
	errs := map[string]string{}

	for nama, tujuan := range map[string]*int{"limit": &p.Limit, "offset": &p.Offset} {
		if v := q.Get(nama); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				errs[nama] = "harus angka"
			}
			*tujuan = n
		}
	}
	if v := q.Get("selesai"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs["selesai"] = "harus true atau false"
		}
		p.Selesai = &b
	}
	if len(errs) > 0 {
		h.fail(w, r, &ValidationError{errs})
		return
	}

	items, total, err := h.svc.List(r.Context(), pemilik(r.Context()), p, q.Get("sort"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{
			"limit": p.Limit, "offset": p.Offset, "total": total, // BARU: total
			"has_more": int64(p.Offset)+int64(len(items)) < total,
		},
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := idDari(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Get(r.Context(), pemilik(r.Context()), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	data(w, http.StatusOK, t)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	t, err := h.svc.Create(r.Context(), pemilik(r.Context()), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/todos/"+strconv.FormatInt(t.ID, 10))
	data(w, http.StatusCreated, t)
}

func (h *Handler) replace(w http.ResponseWriter, r *http.Request) {
	id, ok := idDari(w, r)
	if !ok {
		return
	}
	var in ReplaceInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	t, err := h.svc.Replace(r.Context(), pemilik(r.Context()), id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	data(w, http.StatusOK, t)
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	id, ok := idDari(w, r)
	if !ok {
		return
	}
	var in PatchInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	t, err := h.svc.Patch(r.Context(), pemilik(r.Context()), id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	data(w, http.StatusOK, t)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := idDari(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), pemilik(r.Context()), id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func data(w http.ResponseWriter, status int, v any) {
	httpx.JSON(w, status, map[string]any{"data": v})
}

// idDari menolak id yang bukan bilangan positif (termasuk yang melebihi int64).
func idDari(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "id harus bilangan bulat positif", nil)
		return 0, false
	}
	return id, true
}

// fail: SATU tempat menerjemahkan error domain menjadi response HTTP.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		httpx.Error(w, http.StatusBadRequest, "validation_failed", ve.Error(), ve.Fields)
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrNotFound.Error(), nil)
	case errors.Is(err, context.Canceled):
		// Klien sudah pergi: bukan kesalahan server, tidak ada yang perlu dijawab.
		h.log.InfoContext(r.Context(), "request dibatalkan klien", "request_id", httpx.RequestIDFrom(r.Context()))
	case errors.Is(err, context.DeadlineExceeded):
		h.log.WarnContext(r.Context(), "request melewati batas waktu", "request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusServiceUnavailable, "timeout", "server terlalu lama merespons", nil)
	default:
		h.log.ErrorContext(r.Context(), "error tak terduga", "request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "terjadi kesalahan di server", nil)
	}
}
