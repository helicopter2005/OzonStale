package bootstrap

import (
	"fmt"
	"log"
	"net"

	"dispatch/internal/pb/dispatch_api"
	api "dispatch/internal/transport/grpc"

	"google.golang.org/grpc"
)

func AppRun(dispatchAPI *api.DispatchAPI, address string) {
	if err := runGRPCServer(dispatchAPI, address); err != nil {
		panic(fmt.Errorf("ошибка запуска gRPC-сервера Dispatch: %w", err))
	}
}

func runGRPCServer(dispatchAPI *api.DispatchAPI, address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	dispatch_api.RegisterDispatchServiceServer(server, dispatchAPI)
	log.Printf("gRPC-сервер Dispatch слушает %s", lis.Addr())
	return server.Serve(lis)
}
