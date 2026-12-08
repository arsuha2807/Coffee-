package orders_created_consumer

import (
	"context"

	"coffee/menu/internal/models"
)

type ordersProcessor interface {
	Handle(context.Context, models.OrderCreated) error
}
type OrdersCreatedConsumer struct {
	processor ordersProcessor
	broker    string
	topic     string
}

func NewOrdersCreatedConsumer(processor ordersProcessor, broker, topic string) *OrdersCreatedConsumer {
	return &OrdersCreatedConsumer{processor: processor, broker: broker, topic: topic}
}
