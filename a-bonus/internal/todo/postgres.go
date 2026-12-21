package todo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Urutan kolom sama dengan urutan field struct Todo (dipakai RowToStructByPos).
const kolom = `id, judul, selesai, dibuat_pada, diubah_pada`

func (r *PostgresRepository) List(ctx context.Context, p ListParams) ([]Todo, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+kolom+` FROM bonus_todos
		WHERE ($1::boolean IS NULL OR selesai = $1)
		ORDER BY id LIMIT $2 OFFSET $3`, p.Selesai, p.Limit, p.Offset)
	if err != nil {
		return nil, fmt.Errorf("list todo: %w", err)
	}
	// CollectRows mengurus Next, Scan, Close, dan rows.Err sekaligus.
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

func (r *PostgresRepository) Get(ctx context.Context, id int64) (Todo, error) {
	return r.satu(ctx, "get todo", `SELECT `+kolom+` FROM bonus_todos WHERE id = $1`, id)
}

func (r *PostgresRepository) Create(ctx context.Context, judul string) (Todo, error) {
	return r.satu(ctx, "create todo",
		`INSERT INTO bonus_todos (judul) VALUES ($1) RETURNING `+kolom, judul)
}

// Satu UPDATE atomik: tidak ada jeda "baca lalu tulis", jadi dua PATCH bersamaan
// pada field berbeda tidak saling menimpa. COALESCE: NULL = pertahankan nilai lama.
func (r *PostgresRepository) Update(ctx context.Context, id int64, in PatchInput) (Todo, error) {
	return r.satu(ctx, "update todo", `UPDATE bonus_todos
		SET judul = COALESCE($2, judul), selesai = COALESCE($3, selesai), diubah_pada = now()
		WHERE id = $1 RETURNING `+kolom, id, in.Judul, in.Selesai)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM bonus_todos WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
