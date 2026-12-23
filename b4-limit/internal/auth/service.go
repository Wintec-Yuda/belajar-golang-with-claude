package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // BARU: "-" = tidak pernah ikut ke JSON
	DibuatPada   time.Time `json:"dibuat_pada"`
}

var (
	ErrEmailDipakai = errors.New("email sudah terdaftar")
	ErrLoginSalah   = errors.New("email atau password salah")
	ErrUserTidakAda = errors.New("user tidak ditemukan")
)

type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "input tidak valid" }

type Repository interface {
	Create(ctx context.Context, email, passwordHash string) (User, error) // ErrEmailDipakai
	ByEmail(ctx context.Context, email string) (User, error)              // ErrUserTidakAda
	ByID(ctx context.Context, id int64) (User, error)                     // ErrUserTidakAda
}

// BARU: Mailer didefinisikan di sisi pemakai. Service tidak tahu soal channel atau worker.
type Mailer interface {
	SendWelcome(userID int64, email string) // harus langsung kembali
}

type Service struct {
	mailer    Mailer
	repo      Repository
	cost      int
	hashPalsu []byte
}

// NewService: cost = seberapa lambat bcrypt (bcrypt.DefaultCost di produksi,
// bcrypt.MinCost di test agar cepat).
func NewService(repo Repository, cost int, mailer Mailer) (*Service, error) {
	palsu, err := bcrypt.GenerateFromPassword([]byte("bukan-password-siapa-pun"), cost)
	if err != nil {
		return nil, fmt.Errorf("menyiapkan bcrypt: %w", err)
	}
	return &Service{repo: repo, cost: cost, hashPalsu: palsu, mailer: mailer}, nil
}

func rapikanEmail(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	email = rapikanEmail(email)

	errs := map[string]string{}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || len(email) > 254 {
		errs["email"] = "format email tidak valid"
	}
	// bcrypt hanya memakai 72 BYTE pertama, jadi lebih panjang dari itu ditolak.
	if len(password) < 8 || len(password) > 72 {
		errs["password"] = "harus 8 sampai 72 byte"
	}
	if len(errs) > 0 {
		return User{}, &ValidationError{errs}
	}

	// BARU: password TIDAK PERNAH disimpan. Yang disimpan hash bcrypt: satu arah,
	// sudah berisi salt acak, dan sengaja lambat agar sulit ditebak massal.
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	u, err := s.repo.Create(ctx, email, string(hash))
	if err != nil {
		return User{}, err
	}
	s.mailer.SendWelcome(u.ID, u.Email) // BARU: hanya setelah akun benar-benar tersimpan
	return u, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (User, error) {
	u, err := s.repo.ByEmail(ctx, rapikanEmail(email))
	if errors.Is(err, ErrUserTidakAda) {
		// BARU: tetap jalankan bcrypt walau user tidak ada, supaya waktu responsnya
		// sama. Kalau tidak, penyerang bisa menebak email mana yang terdaftar.
		bcrypt.CompareHashAndPassword(s.hashPalsu, []byte(password))
		return User{}, ErrLoginSalah
	}
	if err != nil {
		return User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return User{}, ErrLoginSalah // pesan SAMA dengan email tak terdaftar
	}
	return u, nil
}

func (s *Service) Profil(ctx context.Context, id int64) (User, error) {
	return s.repo.ByID(ctx, id)
}
