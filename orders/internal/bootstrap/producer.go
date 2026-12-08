package bootstrap

import (
	"coffee/orders/config"
	"coffee/orders/internal/producer"
)

func InitProducer(cfg *config.Config) *producer.KafkaProducer {
	return producer.NewKafkaProducer(cfg.KafkaAddr)
}
