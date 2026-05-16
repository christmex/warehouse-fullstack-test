package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/logique/warehouse/internal/model"
)

type ItemRepository struct {
	pool *pgxpool.Pool
}

func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{pool: pool}
}

func (r *ItemRepository) Create(ctx context.Context, it *model.Item) error {
	const q = `
		INSERT INTO items (id, sku, name, category, unit, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at`
	err := r.pool.QueryRow(ctx, q, it.ID, it.SKU, it.Name, it.Category, it.Unit).
		Scan(&it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrSKUExists
		}
		return err
	}
	return nil
}

type ListItemsFilter struct {
	Search   string
	Category string
	Page     int
	Limit    int
}

func (r *ItemRepository) List(ctx context.Context, f ListItemsFilter) ([]model.Item, int, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 200 {
		f.Limit = 10
	}

	var (
		conds []string
		args  []any
	)
	conds = append(conds, "deleted_at IS NULL")

	if f.Search != "" {
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		conds = append(conds, "(LOWER(sku) LIKE $"+itoa(len(args))+" OR LOWER(name) LIKE $"+itoa(len(args))+")")
	}
	if f.Category != "" {
		args = append(args, f.Category)
		conds = append(conds, "category = $"+itoa(len(args)))
	}

	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM items "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	q := `SELECT id, sku, name, category, unit, created_at, updated_at, deleted_at
		FROM items ` + where + `
		ORDER BY created_at DESC
		LIMIT $` + itoa(len(args)-1) + ` OFFSET $` + itoa(len(args))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.Item, 0)
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(&it.ID, &it.SKU, &it.Name, &it.Category, &it.Unit,
			&it.CreatedAt, &it.UpdatedAt, &it.DeletedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

func (r *ItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Item, error) {
	const q = `SELECT id, sku, name, category, unit, created_at, updated_at, deleted_at
		FROM items WHERE id = $1 AND deleted_at IS NULL`
	var it model.Item
	err := r.pool.QueryRow(ctx, q, id).Scan(&it.ID, &it.SKU, &it.Name, &it.Category,
		&it.Unit, &it.CreatedAt, &it.UpdatedAt, &it.DeletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &it, nil
}

func (r *ItemRepository) Update(ctx context.Context, it *model.Item) error {
	const q = `UPDATE items SET sku=$2, name=$3, category=$4, unit=$5, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.pool.QueryRow(ctx, q, it.ID, it.SKU, it.Name, it.Category, it.Unit).
		Scan(&it.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrSKUExists
		}
		return err
	}
	return nil
}

func (r *ItemRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE items SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *ItemRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM items WHERE id = $1 AND deleted_at IS NULL)`, id,
	).Scan(&exists)
	return exists, err
}

func itoa(i int) string {
	// small helper used only for $N placeholder building
	const digits = "0123456789"
	if i == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = digits[i%10]
		i /= 10
	}
	return string(b[pos:])
}
