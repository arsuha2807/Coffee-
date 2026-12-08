package menu_client

import (
	"context"
	"time"

	"coffee/orders/internal/models"
	pb "coffee/orders/internal/pb/menu_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	RPC pb.MenuServiceClient
}

func (c Client) GetItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := c.RPC.GetMenuItems(ctx, &pb.GetMenuItemsRequest{ItemIds: ids})
	if err != nil {
		return nil, err
	}
	items := []models.MenuItem{}
	for _, item := range response.Items {
		items = append(items, models.MenuItem{
			ID:           item.Id,
			Name:         item.Name,
			PriceKopecks: item.PriceKopecks,
			Available:    item.Available,
		})
	}
	return items, nil
}

func NewMenuClient(addr string) (*Client, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return &Client{RPC: pb.NewMenuServiceClient(conn)}, conn, nil
}
