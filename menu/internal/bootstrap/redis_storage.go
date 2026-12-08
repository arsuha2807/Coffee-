package bootstrap

import (
	"coffee/menu/config"
	"coffee/menu/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.Redis {
	return redisstorage.NewRedisStorage(cfg.RedisAddr)
}
