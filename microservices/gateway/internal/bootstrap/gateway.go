package bootstrap

import (
	"context"
	"fmt"

	"gateway/config"
	"gateway/internal/pb/darkstore/darkstore_api"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitGateway(
	ctx context.Context,
	cfg *config.Config,
) (*runtime.ServeMux, error) {
	mux := runtime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := darkstore_api.RegisterDarkStoreServiceHandlerFromEndpoint(
		ctx,
		mux,
		cfg.Services.Darkstore.Address,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка регистрации Darkstore: %w", err)
	}

	return mux, nil
}
