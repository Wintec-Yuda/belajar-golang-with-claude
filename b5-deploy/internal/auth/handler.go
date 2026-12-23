package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"belajar-golang/b5-deploy/internal/httpx"
)

type Handler struct {
	svc    *Service
	tokens *Tokens
	log    *slog.Logger
}

func NewHandler(svc *Service, tokens *Tokens, log *slog.Logger) *Handler {
	return &Handler{svc: svc, tokens: tokens, log: log}
}

// BARU: limit = pembatas ketat untuk route yang bisa dipakai menebak password.
func (h *Handler) Register(mux *http.ServeMux, limit func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("POST /v1/auth/register", limit(h.register))
	mux.HandleFunc("POST /v1/auth/login", limit(h.login))
	mux.HandleFunc("GET /v1/me", Require(h.tokens)(h.me)) // butuh login
}

type kredensial struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in kredensial
	if !httpx.Decode(w, r, &in) {
		return
	}
	u, err := h.svc.Register(r.Context(), in.Email, in.Password)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"data": u})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in kredensial
	if !httpx.Decode(w, r, &in) {
		return
	}
	u, err := h.svc.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	token, err := h.tokens.Issue(u.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int(h.tokens.TTL.Seconds()),
	}})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	id, _ := UserID(r.Context())
	u, err := h.svc.Profil(r.Context(), id)
	if errors.Is(err, ErrUserTidakAda) { // token sah, tapi akunnya sudah dihapus
		Tolak(w, "akun tidak ada lagi")
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": u})
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		httpx.Error(w, http.StatusBadRequest, "validation_failed", ve.Error(), ve.Fields)
	case errors.Is(err, ErrEmailDipakai):
		httpx.Error(w, http.StatusConflict, "email_taken", err.Error(), nil)
	case errors.Is(err, ErrLoginSalah):
		Tolak(w, err.Error())
	default:
		h.log.ErrorContext(r.Context(), "error tak terduga", "request_id", httpx.RequestIDFrom(r.Context()), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "terjadi kesalahan di server", nil)
	}
}
