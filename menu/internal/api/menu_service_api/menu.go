package menu_service_api

import (
	"context"

	"coffee/menu/internal/models"
	pb "coffee/menu/internal/pb/menu_api"
	pm "coffee/menu/internal/pb/models"
)

func (a *MenuServiceAPI) GetMenu(ctx context.Context, req *pb.GetMenuRequest) (*pb.GetMenuResponse, error) {
	items, err := a.service.List(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.GetMenuResponse{Items: toItems(items)}, nil
}

func (a *MenuServiceAPI) GetMenuItems(ctx context.Context, req *pb.GetMenuItemsRequest) (*pb.GetMenuResponse, error) {
	items, err := a.service.GetItems(ctx, req.GetItemIds())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.GetMenuResponse{Items: toItems(items)}, nil
}

func (a *MenuServiceAPI) UpsertMenuItem(ctx context.Context, req *pb.UpsertMenuItemRequest) (*pm.MenuItem, error) {
	item, err := a.service.Save(ctx, req.GetId(), models.MenuInput{Name: req.GetName(), PriceKopecks: req.GetPriceKopecks(), Available: req.GetAvailable()})
	if err != nil {
		return nil, rpcError(err)
	}
	return toItem(item), nil
}

func toItem(item models.MenuItem) *pm.MenuItem {
	return &pm.MenuItem{Id: item.ID, Name: item.Name, PriceKopecks: item.PriceKopecks, Available: item.Available}
}

func toItems(items []models.MenuItem) []*pm.MenuItem {
	var result []*pm.MenuItem
	for _, item := range items {
		result = append(result, toItem(item))
	}
	return result
}
