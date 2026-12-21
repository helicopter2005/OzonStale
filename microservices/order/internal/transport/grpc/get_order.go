package grpc

import (
	"context"

	"order/internal/pb/order_api"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *OrderAPI) GetOrder(ctx context.Context, req *order_api.GetOrderRequest) (*order_api.GetOrderResponse, error) {
	userID, err := requiredMetadata(ctx, "x-user-id")
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil || id == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "некорректный идентификатор заказа")
	}

	result, err := s.orderService.GetOrder(ctx, userID, id)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &order_api.GetOrderResponse{Order: toProtoOrder(result)}, nil
}
