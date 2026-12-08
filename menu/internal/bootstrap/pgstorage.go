package bootstrap

import (
	"coffee/menu/config"
	"coffee/menu/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	storage, err := pgstorage.NewPGStorage(cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	return storage
}
