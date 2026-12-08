package orders_service_api

import (
	"errors"
	"log"

	"coffee/orders/internal/models"
	pb "coffee/orders/internal/pb/orders_api"
	service "coffee/orders/internal/services/ordersService"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrdersServiceAPI struct {
	pb.UnimplementedOrdersServiceServer
	service *service.Service
}

func New(s *service.Service) *OrdersServiceAPI { return &OrdersServiceAPI{service: s} }
func rpcError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, models.ErrUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	default:
		log.Print(err)
		return status.Error(codes.Internal, "internal error")
	}
}
