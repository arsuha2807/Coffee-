package menu_service_api

import (
	"errors"
	"log"

	"coffee/menu/internal/models"
	pb "coffee/menu/internal/pb/menu_api"
	service "coffee/menu/internal/services/menuService"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MenuServiceAPI struct {
	pb.UnimplementedMenuServiceServer
	service *service.Service
}

func New(s *service.Service) *MenuServiceAPI { return &MenuServiceAPI{service: s} }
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
