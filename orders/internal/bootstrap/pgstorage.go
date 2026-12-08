package bootstrap

import (
	"coffee/orders/config"
	"coffee/orders/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	storage, err := pgstorage.NewPGStorage(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	return storage
}
