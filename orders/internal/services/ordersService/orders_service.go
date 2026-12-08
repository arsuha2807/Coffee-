package ordersService

import (
	"context"

	"coffee/orders/internal/models"
)

type Storage interface {
	SaveOrder(context.Context, models.Order) (models.Order, error)
	GetOrder(context.Context, int64) (models.Order, error)
	ListOrders(context.Context) ([]models.Order, error)
	SetStatus(context.Context, int64, string, string) (models.Order, error)
}

type Menu interface {
	GetItems(context.Context, []int64) ([]models.MenuItem, error)
}

type EventProducer interface {
	SendEvent(ctx context.Context, topic string, eventID string, event interface{}) error
}

type Service struct {
	store    Storage
	menu     Menu
	producer EventProducer
}

func New(store Storage, menu Menu, producer EventProducer) *Service {
	return &Service{
		store:    store,
		menu:     menu,
		producer: producer,
	}
}
