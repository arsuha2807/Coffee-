package bootstrap

import (
	api "coffee/orders/internal/api/orders_service_api"
	service "coffee/orders/internal/services/ordersService"
)

func InitOrdersAPI(s *service.Service) *api.OrdersServiceAPI { return api.New(s) }
