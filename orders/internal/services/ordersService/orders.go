package ordersService

import (
	"context"
	"log"
	"strconv"

	"coffee/orders/internal/models"
)

func (s *Service) Create(ctx context.Context, input models.OrderInput) (models.Order, error) {
	if err := validateOrder(input); err != nil {
		return models.Order{}, err
	}
	var ids []int64
	for _, item := range input.Items {
		ids = append(ids, item.ItemID)
	}
	items, err := s.menu.GetItems(ctx, ids)
	if err != nil {
		return models.Order{}, models.ErrUnavailable
	}
	order := models.Order{Status: "created"}
	for _, requested := range input.Items {
		var selected models.MenuItem
		for _, item := range items {
			if item.ID == requested.ItemID {
				selected = item
				break
			}
		}
		if selected.ID == 0 || !selected.Available {
			return models.Order{}, models.ErrConflict
		}
		if selected.PriceKopecks <= 0 || selected.PriceKopecks > models.MaxPriceKopecks {
			return models.Order{}, models.ErrUnavailable
		}
		order.TotalKopecks += selected.PriceKopecks * requested.Quantity
		order.Items = append(order.Items, models.OrderItem{ItemID: selected.ID, Name: selected.Name, PriceKopecks: selected.PriceKopecks, Quantity: requested.Quantity})
	}
	order, err = s.store.SaveOrder(ctx, order)
	if err != nil {
		return models.Order{}, err
	}
	event := models.OrderCreated{EventID: strconv.FormatInt(order.ID, 10), OrderID: order.ID, Items: input.Items}
	if err := s.producer.SendEvent(ctx, models.OrdersCreatedTopic, event.EventID, event); err != nil {
		log.Printf("send order %d: %v", order.ID, err)
	}
	return order, nil
}

func (s *Service) Get(ctx context.Context, id int64) (models.Order, error) {
	if id <= 0 {
		return models.Order{}, models.ErrInvalid
	}
	return s.store.GetOrder(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]models.Order, error) {
	return s.store.ListOrders(ctx)
}

func (s *Service) ChangeStatus(ctx context.Context, id int64, next string) (models.Order, error) {
	if id <= 0 || (next != "preparing" && next != "ready") {
		return models.Order{}, models.ErrInvalid
	}
	order, err := s.store.GetOrder(ctx, id)
	if err != nil {
		return models.Order{}, err
	}
	requiredStatus := "created"
	if next == "ready" {
		requiredStatus = "preparing"
	}
	if order.Status != requiredStatus {
		return models.Order{}, models.ErrConflict
	}
	return s.store.SetStatus(ctx, id, order.Status, next)
}
