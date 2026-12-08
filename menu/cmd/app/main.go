package main

import (
	"context"
	"os"

	"coffee/menu/config"
	"coffee/menu/internal/bootstrap"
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
	cache := bootstrap.InitRedisStorage(cfg)
	defer cache.Close()
	service := bootstrap.InitMenuService(storage, cache)
	processor := bootstrap.InitOrdersProcessor(service)
	consumer := bootstrap.InitOrdersCreatedConsumer(cfg, processor)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go consumer.Consume(ctx)
	api := bootstrap.InitMenuAPI(service)
	bootstrap.AppRun(cfg, api)
}
