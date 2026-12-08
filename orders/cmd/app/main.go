package main

import (
	"os"

	"coffee/orders/config"
	"coffee/orders/internal/bootstrap"
)

func main() {
	path := os.Getenv("configPath")
	if path == "" {
		path = "config.yaml"
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		panic(err)
	}
	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()
	client, conn := bootstrap.InitMenuClient(cfg)
	defer conn.Close()
	producer := bootstrap.InitProducer(cfg)
	defer producer.Close()
	service := bootstrap.InitOrdersService(storage, client, producer)
	api := bootstrap.InitOrdersAPI(service)
	bootstrap.AppRun(cfg, api)
}
