package ordersService

import "coffee/orders/internal/models"

func validateOrder(input models.OrderInput) error {
	if len(input.Items) == 0 || len(input.Items) > 100 {
		return models.ErrInvalid
	}
	seen := make(map[int64]bool)
	for _, item := range input.Items {
		if item.ItemID <= 0 || item.Quantity <= 0 || item.Quantity > 1000 || seen[item.ItemID] {
			return models.ErrInvalid
		}
		seen[item.ItemID] = true
	}
	return nil
}
