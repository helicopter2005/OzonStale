package grpc

import (
	"context"

	"order/internal/pb/order_api"
	"order/internal/services/order"
)

func (s *OrderAPI) CreateOrder(ctx context.Context, req *order_api.CreateOrderRequest) (*order_api.CreateOrderResponse, error) {
	userID, err := requiredMetadata(ctx, "x-user-id")
	if err != nil {
		return nil, err
	}
	key, err := requiredMetadata(ctx, "idempotency-key")
	if err != nil {
		return nil, err
	}

	result, err := s.orderService.CreateOrder(ctx, order.CreateOrderRequest{
		UserID:         userID,
		IdempotencyKey: key,
		Address:        req.GetAddress(),
		Items:          toDomainOrderItems(req.GetItems()),
	})
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &order_api.CreateOrderResponse{Order: toProtoOrder(result)}, nil
}
