package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrSKUExists       = errors.New("sku already exists")
	ErrNegativeStock   = errors.New("stock cannot be negative")
	ErrLocationMissing = errors.New("location not found")
	ErrItemMissing     = errors.New("item not found")
)

type Item struct {
	ID        uuid.UUID  `json:"id"`
	SKU       string     `json:"sku"`
	Name      string     `json:"name"`
	Category  string     `json:"category"`
	Unit      string     `json:"unit"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Location struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Zone string    `json:"zone"`
	Type string    `json:"type"`
}

type Stock struct {
	ID         uuid.UUID `json:"id"`
	ItemID     uuid.UUID `json:"item_id"`
	LocationID uuid.UUID `json:"location_id"`
	Qty        int       `json:"qty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type StockView struct {
	Stock
	LocationCode string `json:"location_code"`
	LocationZone string `json:"location_zone"`
}
