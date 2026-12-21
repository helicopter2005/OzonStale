package grpc

import (
	"context"

	"order/internal/pb/order_api"
)

func (s *OrderAPI) ListOrders(ctx context.Context, _ *order_api.ListOrdersRequest) (*order_api.ListOrdersResponse, error) {
	userID, err := requiredMetadata(ctx, "x-user-id")
	if err != nil {
		return nil, err
	}
	orders, err := s.orderService.ListOrders(ctx, userID)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &order_api.ListOrdersResponse{Orders: toProtoOrders(orders)}, nil
}
