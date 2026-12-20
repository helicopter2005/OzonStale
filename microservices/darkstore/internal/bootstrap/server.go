package bootstrap

import (
	"darkstore/internal/pb/darkstore_api"
	api "darkstore/internal/transport/grpc"
	"fmt"
	"net"

	"google.golang.org/grpc"
)

func AppRun(api api.DarkStoreAPI, address string) {
	if err := runGRPCServer(api, address); err != nil {
		panic(fmt.Errorf("failed to run grpc server: %w", err))
	}
}

func runGRPCServer(api api.DarkStoreAPI, address string) error {
	lis, err := net.Listen("tcp", address)

	if err != nil {
		return err
	}

	s := grpc.NewServer()
	darkstore_api.RegisterDarkStoreServiceServer(s, &api)

	return s.Serve(lis)

}
