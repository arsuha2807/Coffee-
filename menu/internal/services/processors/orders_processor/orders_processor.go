package orders_processor

import (
	"context"

	"coffee/menu/internal/models"
)

type menuService interface {
	HandleEvent(context.Context, models.OrderCreated) error
}
type OrdersProcessor struct{ service menuService }

func NewOrdersProcessor(service menuService) *OrdersProcessor {
	return &OrdersProcessor{service: service}
}
