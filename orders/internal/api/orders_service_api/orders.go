package orders_service_api

import (
	"context"
	"time"

	"coffee/orders/internal/models"
	pm "coffee/orders/internal/pb/models"
	pb "coffee/orders/internal/pb/orders_api"
)

func (a *OrdersServiceAPI) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pm.Order, error) {
	input := models.OrderInput{}
	for _, item := range req.GetItems() {
		input.Items = append(input.Items, models.Quantity{ItemID: item.GetItemId(), Quantity: item.GetQuantity()})
	}
	order, err := a.service.Create(ctx, input)
	if err != nil {
		return nil, rpcError(err)
	}
	return toOrder(order), nil
}

func (a *OrdersServiceAPI) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pm.Order, error) {
	order, err := a.service.Get(ctx, req.GetId())
	if err != nil {
		return nil, rpcError(err)
	}
	return toOrder(order), nil
}

func (a *OrdersServiceAPI) GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.GetOrdersResponse, error) {
	orders, err := a.service.List(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.GetOrdersResponse{}
	for _, order := range orders {
		response.Orders = append(response.Orders, toOrder(order))
	}
	return response, nil
}

func (a *OrdersServiceAPI) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pm.Order, error) {
	order, err := a.service.ChangeStatus(ctx, req.GetId(), req.GetStatus())
	if err != nil {
		return nil, rpcError(err)
	}
	return toOrder(order), nil
}

func toOrder(order models.Order) *pm.Order {
	result := &pm.Order{Id: order.ID, Status: order.Status, TotalKopecks: order.TotalKopecks, CreatedAt: order.CreatedAt.Format(time.RFC3339)}
	for _, item := range order.Items {
		result.Items = append(result.Items, &pm.OrderItem{ItemId: item.ItemID, Name: item.Name, PriceKopecks: item.PriceKopecks, Quantity: item.Quantity})
	}
	return result
}
