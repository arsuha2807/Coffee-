package bootstrap

import (
	"coffee/orders/internal/clients/menu_client"
	"coffee/orders/internal/producer"
	service "coffee/orders/internal/services/ordersService"
	"coffee/orders/internal/storage/pgstorage"
)

func InitOrdersService(storage *pgstorage.PGstorage, menu *menu_client.Client, producer *producer.KafkaProducer) *service.Service {
	return service.New(storage, menu, producer)
}
