package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/logique/warehouse/internal/model"
)

type StockRepository struct {
	pool *pgxpool.Pool
}

func NewStockRepository(pool *pgxpool.Pool) *StockRepository {
	return &StockRepository{pool: pool}
}

// Receive applies an additive quantity for (item, location) atomically.
// The transaction enforces stock >= 0 inside the DB as a final safety net,
// even though the service layer is the source of truth for validation.
func (r *StockRepository) Receive(ctx context.Context, itemID, locationID uuid.UUID, qty int) (*model.Stock, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Upsert with row-lock semantics via ON CONFLICT.
	var s model.Stock
	const q = `
		INSERT INTO stocks (id, item_id, location_id, qty, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (item_id, location_id) DO UPDATE
		SET qty = stocks.qty + EXCLUDED.qty, updated_at = NOW()
		RETURNING id, item_id, location_id, qty, updated_at`
	err = tx.QueryRow(ctx, q, uuid.New(), itemID, locationID, qty).
		Scan(&s.ID, &s.ItemID, &s.LocationID, &s.Qty, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if s.Qty < 0 {
		return nil, model.ErrNegativeStock
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO stock_movements (id, item_id, location_id, qty, kind, created_at)
		 VALUES ($1, $2, $3, $4, 'receive', NOW())`,
		uuid.New(), itemID, locationID, qty,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StockRepository) ListByItem(ctx context.Context, itemID uuid.UUID) ([]model.StockView, error) {
	const q = `
		SELECT s.id, s.item_id, s.location_id, s.qty, s.updated_at, l.code, l.zone
		FROM stocks s
		JOIN locations l ON l.id = s.location_id
		WHERE s.item_id = $1
		ORDER BY l.code`
	rows, err := r.pool.Query(ctx, q, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.StockView, 0)
	for rows.Next() {
		var s model.StockView
		if err := rows.Scan(&s.ID, &s.ItemID, &s.LocationID, &s.Qty, &s.UpdatedAt,
			&s.LocationCode, &s.LocationZone); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *StockRepository) GetByItemLocation(ctx context.Context, itemID, locationID uuid.UUID) (*model.Stock, error) {
	const q = `SELECT id, item_id, location_id, qty, updated_at
		FROM stocks WHERE item_id = $1 AND location_id = $2`
	var s model.Stock
	err := r.pool.QueryRow(ctx, q, itemID, locationID).
		Scan(&s.ID, &s.ItemID, &s.LocationID, &s.Qty, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}
