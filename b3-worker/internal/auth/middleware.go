package auth

import (
	"context"
	"net/http"
	"strings"

	"belajar-golang/b3-worker/internal/httpx"
)

type ctxKey struct{}

// WithUserID dan UserID: id user yang sudah terbukti login, dibawa lewat context.
func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(ctxKey{}).(int64)
	return id, ok
}

func Tolak(w http.ResponseWriter, pesan string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", pesan, nil)
}

// BARU: Require membungkus SATU handler (bukan semua route): hanya route yang
// dibungkus yang butuh login. Mirip @UseGuards di NestJS atau middleware('auth') di Laravel.
func Require(tokens *Tokens) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// Format: "Authorization: Bearer <token>"
			skema, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if !ok || !strings.EqualFold(skema, "Bearer") {
				Tolak(w, "kirim header Authorization: Bearer TOKEN")
				return
			}
			id, err := tokens.Parse(token)
			if err != nil {
				Tolak(w, err.Error())
				return
			}
			next(w, r.WithContext(WithUserID(r.Context(), id)))
		}
	}
}
