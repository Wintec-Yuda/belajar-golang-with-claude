package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const kolom = `id, email, password_hash, dibuat_pada`

func (r *PostgresRepository) satu(ctx context.Context, sql string, args ...any) (User, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return User{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[User])
}

func (r *PostgresRepository) Create(ctx context.Context, email, hash string) (User, error) {
	u, err := r.satu(ctx,
		`INSERT INTO b1_users (email, password_hash) VALUES ($1, $2) RETURNING `+kolom, email, hash)
	// BARU: 23505 = unique_violation. Keunikan dijaga database, bukan "cek dulu baru
	// insert" (dua pendaftaran bersamaan bisa lolos dua-duanya).
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailDipakai
	}
	if err != nil {
		return User{}, fmt.Errorf("buat user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) cari(ctx context.Context, sql string, arg any) (User, error) {
	u, err := r.satu(ctx, sql, arg)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserTidakAda
	}
	if err != nil {
		return User{}, fmt.Errorf("cari user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) ByEmail(ctx context.Context, email string) (User, error) {
	return r.cari(ctx, `SELECT `+kolom+` FROM b1_users WHERE email = $1`, email)
}

func (r *PostgresRepository) ByID(ctx context.Context, id int64) (User, error) {
	return r.cari(ctx, `SELECT `+kolom+` FROM b1_users WHERE id = $1`, id)
}
