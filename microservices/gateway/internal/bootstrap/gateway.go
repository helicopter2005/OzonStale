package bootstrap

import (
	"context"
	"fmt"

	"gateway/config"
	"gateway/internal/pb/darkstore/darkstore_api"
	"gateway/internal/pb/dispatch/dispatch_api"
	"gateway/internal/pb/order/order_api"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitGateway(
	ctx context.Context,
	cfg *config.Config,
) (*runtime.ServeMux, error) {
	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(incomingHeaderMatcher),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	err := darkstore_api.RegisterDarkStoreServiceHandlerFromEndpoint(
		ctx,
		mux,
		cfg.Services.Darkstore.Address,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка регистрации Darkstore: %w", err)
	}

	err = order_api.RegisterOrderServiceHandlerFromEndpoint(
		ctx,
		mux,
		cfg.Services.Order.Address,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка регистрации Order: %w", err)
	}

	if err := dispatch_api.RegisterDispatchServiceHandlerFromEndpoint(ctx, mux, cfg.Services.Dispatch.Address, opts); err != nil {
		return nil, fmt.Errorf("ошибка регистрации Dispatch: %w", err)
	}
	return mux, nil
}
