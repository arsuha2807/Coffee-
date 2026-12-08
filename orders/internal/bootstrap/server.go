package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"coffee/orders/config"
	api "coffee/orders/internal/api/orders_service_api"
	pb "coffee/orders/internal/pb/orders_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(cfg *config.Config, service *api.OrdersServiceAPI) {
	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer()
	pb.RegisterOrdersServiceServer(s, service)
	go func() {
		log.Print("gRPC: ", cfg.GRPCAddr)
		if err := s.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()
	if err := runGatewayServer(cfg); err != nil {
		log.Fatal(err)
	}
}

func runGatewayServer(cfg *config.Config) error {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterOrdersServiceHandlerFromEndpoint(context.Background(), mux, "localhost"+cfg.GRPCAddr, opts); err != nil {
		return err
	}
	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "internal/pb/swagger/orders_api/orders.swagger.json")
	})
	r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	r.Mount("/", mux)
	log.Print("HTTP: ", cfg.HTTPAddr)
	return (&http.Server{Addr: cfg.HTTPAddr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second}).ListenAndServe()
}
