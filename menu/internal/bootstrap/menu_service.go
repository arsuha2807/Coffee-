package bootstrap

import (
	service "coffee/menu/internal/services/menuService"
	"coffee/menu/internal/storage/pgstorage"
	"coffee/menu/internal/storage/redisstorage"
)

func InitMenuService(storage *pgstorage.PGstorage, cache *redisstorage.Redis) *service.Service {
	return service.New(storage, cache)
}
