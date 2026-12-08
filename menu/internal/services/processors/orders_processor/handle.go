package orders_processor

import (
	"context"

	"coffee/menu/internal/models"
)

func (p *OrdersProcessor) Handle(ctx context.Context, event models.OrderCreated) error {
	return p.service.HandleEvent(ctx, event)
}
