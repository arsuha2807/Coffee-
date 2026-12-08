package menuService

import (
	"unicode/utf8"

	"coffee/menu/internal/models"
)

func validateIDs(ids []int64) error {
	if len(ids) == 0 || len(ids) > 100 {
		return models.ErrInvalid
	}
	for _, id := range ids {
		if id <= 0 {
			return models.ErrInvalid
		}
	}
	return nil
}

func validateItem(id int64, input models.MenuInput) error {
	if id < 0 {
		return models.ErrInvalid
	}
	n := utf8.RuneCountInString(input.Name)
	if n == 0 || n > 120 {
		return models.ErrInvalid
	}
	if input.PriceKopecks <= 0 || input.PriceKopecks > models.MaxPriceKopecks {
		return models.ErrInvalid
	}
	return nil
}

func validateEvent(event models.OrderCreated) error {
	if event.EventID == "" || len(event.EventID) > 128 {
		return models.ErrInvalid
	}
	if event.OrderID <= 0 || len(event.Items) == 0 || len(event.Items) > 100 {
		return models.ErrInvalid
	}
	seen := make(map[int64]bool)
	for _, item := range event.Items {
		if item.ItemID <= 0 || item.Quantity <= 0 || item.Quantity > 1000 || seen[item.ItemID] {
			return models.ErrInvalid
		}
		seen[item.ItemID] = true
	}
	return nil
}
