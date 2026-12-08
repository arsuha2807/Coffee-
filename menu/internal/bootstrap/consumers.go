package bootstrap

import (
	"coffee/menu/config"
	"coffee/menu/internal/consumer/orders_created_consumer"
	"coffee/menu/internal/services/processors/orders_processor"
)

func InitOrdersCreatedConsumer(cfg *config.Config, p *orders_processor.OrdersProcessor) *orders_created_consumer.OrdersCreatedConsumer {
	return orders_created_consumer.NewOrdersCreatedConsumer(p, cfg.KafkaAddr, "orders.created")
}
