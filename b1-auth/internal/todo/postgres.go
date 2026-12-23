package todo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BARU: SEMUA query menyaring user_id. Todo milik orang lain diperlakukan seperti
// tidak ada (404), sehingga id yang ditebak tidak membocorkan apa pun (mencegah IDOR).
type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Urutan kolom sama dengan urutan field struct Todo (dipakai RowToStructByPos).
const kolom = `id, judul, selesai, dibuat_pada, diubah_pada`

func (r *PostgresRepository) List(ctx context.Context, userID int64, p ListParams) ([]Todo, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+kolom+` FROM b1_todos
		WHERE user_id = $1 AND ($2::boolean IS NULL OR selesai = $2)
		ORDER BY id LIMIT $3 OFFSET $4`, userID, p.Selesai, p.Limit, p.Offset)
	if err != nil {
		return nil, fmt.Errorf("list todo: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Todo])
	if err != nil {
		return nil, fmt.Errorf("baca todo: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) satu(ctx context.Context, op, sql string, args ...any) (Todo, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return Todo{}, fmt.Errorf("%s: %w", op, err)
	}
	t, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Todo])
	if errors.Is(err, pgx.ErrNoRows) {
		return Todo{}, ErrNotFound
	}
	if err != nil {
		return Todo{}, fmt.Errorf("%s: %w", op, err)
	}
	return t, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, id int64) (Todo, error) {
	return r.satu(ctx, "get todo",
		`SELECT `+kolom+` FROM b1_todos WHERE id = $1 AND user_id = $2`, id, userID)
}

func (r *PostgresRepository) Create(ctx context.Context, userID int64, judul string) (Todo, error) {
	return r.satu(ctx, "create todo",
		`INSERT INTO b1_todos (user_id, judul) VALUES ($1, $2) RETURNING `+kolom, userID, judul)
}

func (r *PostgresRepository) Update(ctx context.Context, userID, id int64, in PatchInput) (Todo, error) {
	return r.satu(ctx, "update todo", `UPDATE b1_todos
		SET judul = COALESCE($3, judul), selesai = COALESCE($4, selesai), diubah_pada = now()
		WHERE id = $1 AND user_id = $2 RETURNING `+kolom, id, userID, in.Judul, in.Selesai)
}

func (r *PostgresRepository) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM b1_todos WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
