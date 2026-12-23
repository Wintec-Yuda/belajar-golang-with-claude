package todo

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

// BARU: nama kolom TIDAK BISA dikirim lewat placeholder ($1 hanya untuk nilai),
// jadi harus disambung ke string SQL. Agar aman, yang disambung selalu teks tetap
// dari map ini, tidak pernah teks dari klien.
var urutanSQL = map[string]string{
	"id": "id", "judul": "judul", "dibuat_pada": "dibuat_pada", "diubah_pada": "diubah_pada",
}

// BARU: %, _ dan \ punya arti khusus di LIKE. Di-escape agar dicari apa adanya.
var escapeLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Syarat yang sama dipakai untuk menghitung total dan mengambil halaman.
const syaratList = ` FROM b2_todos
	WHERE user_id = $1
	  AND ($2::boolean IS NULL OR selesai = $2)
	  AND ($3::text = '' OR judul ILIKE '%' || $3 || '%')` // ILIKE: abaikan huruf besar/kecil

func (r *PostgresRepository) List(ctx context.Context, userID int64, p ListParams) ([]Todo, int64, error) {
	kolomSort, ok := urutanSQL[p.Sort]
	if !ok {
		return nil, 0, fmt.Errorf("list todo: kolom urut %q tidak dikenal", p.Sort)
	}
	arah := "ASC"
	if p.Desc {
		arah = "DESC"
	}
	filter := []any{userID, p.Selesai, escapeLike.Replace(p.Q)}

	// BARU: total dihitung terpisah, supaya tetap benar walau offset melewati data terakhir.
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+syaratList, filter...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung todo: %w", err)
	}

	// BARU: ", id" sebagai penentu kedua. Tanpa itu, baris bernilai sama bisa
	// berpindah antar halaman (muncul dua kali atau hilang).
	sql := `SELECT ` + kolom + syaratList +
		` ORDER BY ` + kolomSort + ` ` + arah + `, id ` + arah + ` LIMIT $4 OFFSET $5`
	rows, err := r.pool.Query(ctx, sql, append(filter, p.Limit, p.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list todo: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Todo])
	if err != nil {
		return nil, 0, fmt.Errorf("baca todo: %w", err)
	}
	return items, total, nil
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
		`SELECT `+kolom+` FROM b2_todos WHERE id = $1 AND user_id = $2`, id, userID)
}

func (r *PostgresRepository) Create(ctx context.Context, userID int64, judul string) (Todo, error) {
	return r.satu(ctx, "create todo",
		`INSERT INTO b2_todos (user_id, judul) VALUES ($1, $2) RETURNING `+kolom, userID, judul)
}

func (r *PostgresRepository) Update(ctx context.Context, userID, id int64, in PatchInput) (Todo, error) {
	return r.satu(ctx, "update todo", `UPDATE b2_todos
		SET judul = COALESCE($3, judul), selesai = COALESCE($4, selesai), diubah_pada = now()
		WHERE id = $1 AND user_id = $2 RETURNING `+kolom, id, userID, in.Judul, in.Selesai)
}

func (r *PostgresRepository) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM b2_todos WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
