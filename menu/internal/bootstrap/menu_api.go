package bootstrap

import (
	api "coffee/menu/internal/api/menu_service_api"
	service "coffee/menu/internal/services/menuService"
)

func InitMenuAPI(s *service.Service) *api.MenuServiceAPI { return api.New(s) }
