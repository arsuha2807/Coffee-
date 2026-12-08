package models

import (
	"errors"
)

const MaxPriceKopecks = 1_000_000_000

var (
	ErrInvalid     = errors.New("invalid input")
	ErrNotFound    = errors.New("not found")
	ErrConflict    = errors.New("conflict")
	ErrUnavailable = errors.New("menu unavailable")
)

type MenuItem struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	PriceKopecks int64  `json:"price_kopecks"`
	Available    bool   `json:"available"`
}

type MenuInput struct {
	Name         string `json:"name"`
	PriceKopecks int64  `json:"price_kopecks"`
	Available    bool   `json:"available"`
}

type Quantity struct {
	ItemID   int64 `json:"item_id"`
	Quantity int64 `json:"quantity"`
}

type OrderCreated struct {
	EventID string     `json:"event_id"`
	OrderID int64      `json:"order_id"`
	Items   []Quantity `json:"items"`
}

type Stat struct {
	ItemID          int64  `json:"item_id"`
	Name            string `json:"name"`
	OrderedQuantity int64  `json:"ordered_quantity"`
}
