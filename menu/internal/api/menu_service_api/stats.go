package menu_service_api

import (
	"context"

	pb "coffee/menu/internal/pb/menu_api"
	pm "coffee/menu/internal/pb/models"
)

func (a *MenuServiceAPI) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.GetStatsResponse, error) {
	stats, err := a.service.Stats(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	response := &pb.GetStatsResponse{}
	for _, s := range stats {
		response.Stats = append(response.Stats, &pm.Stat{ItemId: s.ItemID, Name: s.Name, OrderedQuantity: s.OrderedQuantity})
	}
	return response, nil
}
