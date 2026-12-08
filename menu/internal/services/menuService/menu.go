package menuService

import (
	"context"
	"log"
	"strings"

	"coffee/menu/internal/models"
)

func (s *Service) List(ctx context.Context) ([]models.MenuItem, error) {
	if items, err := s.cache.Get(ctx); err == nil {
		return items, nil
	}
	items, err := s.store.ListMenu(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, items); err != nil {
		log.Printf("cache menu: %v", err)
	}
	return items, nil
}

func (s *Service) GetItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	if err := validateIDs(ids); err != nil {
		return nil, err
	}
	return s.store.GetMenuItems(ctx, ids)
}

func (s *Service) Save(ctx context.Context, id int64, input models.MenuInput) (models.MenuItem, error) {
	input.Name = strings.TrimSpace(input.Name)
	if err := validateItem(id, input); err != nil {
		return models.MenuItem{}, err
	}
	var item models.MenuItem
	var err error
	if id == 0 {
		item, err = s.store.CreateMenuItem(ctx, input)
	} else {
		item, err = s.store.UpdateMenuItem(ctx, id, input)
	}
	if err != nil {
		return models.MenuItem{}, err
	}
	if err := s.cache.Delete(ctx); err != nil {
		log.Printf("delete menu cache: %v", err)
	}
	return item, nil
}
