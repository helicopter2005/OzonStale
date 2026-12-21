package bootstrap

import (
	"fmt"
	"log"
	"net"

	"order/internal/pb/order_api"
	api "order/internal/transport/grpc"

	"google.golang.org/grpc"
)

func AppRun(orderAPI *api.OrderAPI, address string) {
	if err := runGRPCServer(orderAPI, address); err != nil {
		panic(fmt.Errorf("ошибка запуска gRPC-сервера Order: %w", err))
	}
}

func runGRPCServer(orderAPI *api.OrderAPI, address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	order_api.RegisterOrderServiceServer(server, orderAPI)
	log.Printf("gRPC-сервер Order слушает %s", lis.Addr())
	return server.Serve(lis)
}
