package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/logique/warehouse/internal/model"
	"github.com/logique/warehouse/internal/repository"
)

type StockService struct {
	stocks    *repository.StockRepository
	items     *repository.ItemRepository
	locations *repository.LocationRepository
	log       *slog.Logger
}

func NewStockService(
	stocks *repository.StockRepository,
	items *repository.ItemRepository,
	locations *repository.LocationRepository,
	log *slog.Logger,
) *StockService {
	return &StockService{stocks: stocks, items: items, locations: locations, log: log}
}

type ReceiveInput struct {
	ItemID     uuid.UUID
	LocationID uuid.UUID
	Qty        int
}

// Receive validates inputs at the service layer (per spec) before touching
// the database. Negative or zero quantities are rejected here so the rule
// is enforced regardless of which repository implementation is used.
func (s *StockService) Receive(ctx context.Context, in ReceiveInput) (*model.Stock, error) {
	if in.Qty <= 0 {
		return nil, model.ErrNegativeStock
	}

	itemOK, err := s.items.Exists(ctx, in.ItemID)
	if err != nil {
		return nil, err
	}
	if !itemOK {
		return nil, model.ErrItemMissing
	}
	locOK, err := s.locations.Exists(ctx, in.LocationID)
	if err != nil {
		return nil, err
	}
	if !locOK {
		return nil, model.ErrLocationMissing
	}

	st, err := s.stocks.Receive(ctx, in.ItemID, in.LocationID, in.Qty)
	if err != nil {
		return nil, err
	}

	s.log.Info("stock_movement",
		"kind", "receive",
		"item_id", in.ItemID,
		"location_id", in.LocationID,
		"qty", in.Qty,
		"resulting_qty", st.Qty,
	)
	return st, nil
}

func (s *StockService) ListByItem(ctx context.Context, itemID uuid.UUID) ([]model.StockView, error) {
	ok, err := s.items.Exists(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrItemMissing
	}
	return s.stocks.ListByItem(ctx, itemID)
}
