package menuService

import (
	"context"

	"coffee/menu/internal/models"
)

type Storage interface {
	ListMenu(context.Context) ([]models.MenuItem, error)
	GetMenuItems(context.Context, []int64) ([]models.MenuItem, error)
	CreateMenuItem(context.Context, models.MenuInput) (models.MenuItem, error)
	UpdateMenuItem(context.Context, int64, models.MenuInput) (models.MenuItem, error)
	Stats(context.Context) ([]models.Stat, error)
	ApplyEvent(context.Context, models.OrderCreated) error
}

type Cache interface {
	Get(context.Context) ([]models.MenuItem, error)
	Set(context.Context, []models.MenuItem) error
	Delete(context.Context) error
}

type Service struct {
	store Storage
	cache Cache
}

func New(store Storage, cache Cache) *Service {
	return &Service{
		store: store,
		cache: cache,
	}
}
