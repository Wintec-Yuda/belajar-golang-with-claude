// Package auth: pendaftaran, login, dan pemeriksaan token.
package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const penerbit = "b3-worker"

var ErrTokenTidakValid = errors.New("token tidak valid atau kedaluwarsa")

// Tokens membuat dan memeriksa JWT.
// JWT = data yang DITANDATANGANI, bukan dienkripsi: isinya bisa dibaca siapa saja,
// tapi tidak bisa diubah tanpa secret. Jangan taruh data rahasia di dalamnya.
type Tokens struct {
	secret []byte
	TTL    time.Duration
}

func NewTokens(secret string, ttl time.Duration) *Tokens {
	return &Tokens{secret: []byte(secret), TTL: ttl}
}

func (t *Tokens) Issue(userID int64) (string, error) {
	now := time.Now()
	// BARU: claims = isi token. "sub" = milik siapa, "exp" = kedaluwarsa.
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    penerbit,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(t.TTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

// Parse memeriksa tanda tangan dan masa berlaku, lalu mengembalikan id user.
func (t *Tokens) Parse(token string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		// BARU: WAJIB mengunci algoritma. Tanpa ini, penyerang bisa mencoba
		// memilih algoritma sendiri lewat header token.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(penerbit),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, ErrTokenTidakValid
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id < 1 {
		return 0, ErrTokenTidakValid
	}
	return id, nil
}
