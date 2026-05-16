package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/logique/warehouse/internal/model"
	"github.com/logique/warehouse/internal/repository"
)

type ItemService struct {
	repo *repository.ItemRepository
	log  *slog.Logger
}

func NewItemService(repo *repository.ItemRepository, log *slog.Logger) *ItemService {
	return &ItemService{repo: repo, log: log}
}

type CreateItemInput struct {
	SKU      string
	Name     string
	Category string
	Unit     string
}

func (s *ItemService) Create(ctx context.Context, in CreateItemInput) (*model.Item, error) {
	it := &model.Item{
		ID:       uuid.New(),
		SKU:      strings.TrimSpace(in.SKU),
		Name:     strings.TrimSpace(in.Name),
		Category: strings.TrimSpace(in.Category),
		Unit:     strings.TrimSpace(in.Unit),
	}
	if err := s.repo.Create(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}

func (s *ItemService) List(ctx context.Context, f repository.ListItemsFilter) ([]model.Item, int, error) {
	return s.repo.List(ctx, f)
}

func (s *ItemService) Get(ctx context.Context, id uuid.UUID) (*model.Item, error) {
	return s.repo.GetByID(ctx, id)
}

type UpdateItemInput struct {
	SKU      string
	Name     string
	Category string
	Unit     string
}

func (s *ItemService) Update(ctx context.Context, id uuid.UUID, in UpdateItemInput) (*model.Item, error) {
	it, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	it.SKU = strings.TrimSpace(in.SKU)
	it.Name = strings.TrimSpace(in.Name)
	it.Category = strings.TrimSpace(in.Category)
	it.Unit = strings.TrimSpace(in.Unit)
	if err := s.repo.Update(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}

func (s *ItemService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id)
}
