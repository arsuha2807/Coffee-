package bootstrap

import (
	service "coffee/menu/internal/services/menuService"
	"coffee/menu/internal/services/processors/orders_processor"
)

func InitOrdersProcessor(s *service.Service) *orders_processor.OrdersProcessor {
	return orders_processor.NewOrdersProcessor(s)
}
