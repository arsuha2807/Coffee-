package menuService

import (
	"context"

	"coffee/menu/internal/models"
)

func (s *Service) Stats(ctx context.Context) ([]models.Stat, error) {
	return s.store.Stats(ctx)
}

func (s *Service) HandleEvent(ctx context.Context, event models.OrderCreated) error {
	if err := validateEvent(event); err != nil {
		return err
	}
	return s.store.ApplyEvent(ctx, event)
}
