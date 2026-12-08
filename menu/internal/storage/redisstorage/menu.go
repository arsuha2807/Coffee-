package redisstorage

import (
	"context"
	"encoding/json"
	"time"

	"coffee/menu/internal/models"
)

const MenuKey = "menu:items"

func (r Redis) Get(ctx context.Context) ([]models.MenuItem, error) {
	data, err := r.Client.Get(ctx, MenuKey).Bytes()
	if err != nil {
		return nil, err
	}

	var items []models.MenuItem
	err = json.Unmarshal(data, &items)
	return items, err
}

func (r Redis) Set(ctx context.Context, items []models.MenuItem) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}

	return r.Client.Set(ctx, MenuKey, data, 30*time.Second).Err()
}

func (r Redis) Delete(ctx context.Context) error {
	return r.Client.Del(ctx, MenuKey).Err()
}
