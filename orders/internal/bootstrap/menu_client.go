package bootstrap

import (
	"coffee/orders/config"
	"coffee/orders/internal/clients/menu_client"

	"google.golang.org/grpc"
)

func InitMenuClient(cfg *config.Config) (*menu_client.Client, *grpc.ClientConn) {
	client, conn, err := menu_client.NewMenuClient(cfg.MenuGRPCAddr)
	if err != nil {
		panic(err)
	}
	return client, conn
}
