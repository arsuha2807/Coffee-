package models

import (
	"errors"
	"time"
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

type OrderInput struct {
	Items []Quantity `json:"items"`
}

type Quantity struct {
	ItemID   int64 `json:"item_id"`
	Quantity int64 `json:"quantity"`
}

type OrderItem struct {
	ItemID       int64  `json:"item_id"`
	Name         string `json:"name"`
	PriceKopecks int64  `json:"price_kopecks"`
	Quantity     int64  `json:"quantity"`
}

type Order struct {
	ID           int64       `json:"id"`
	Status       string      `json:"status"`
	TotalKopecks int64       `json:"total_kopecks"`
	CreatedAt    time.Time   `json:"created_at"`
	Items        []OrderItem `json:"items"`
}

type OrderCreated struct {
	EventID string     `json:"event_id"`
	OrderID int64      `json:"order_id"`
	Items   []Quantity `json:"items"`
}

const OrdersCreatedTopic = "orders.created"
