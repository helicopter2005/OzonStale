package grpc

import (
	"context"
	"errors"

	"darkstore/internal/models"
	"darkstore/internal/pb/darkstore_api"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *DarkStoreAPI) TakeStock(ctx context.Context,
	req *darkstore_api.TakeStockRequest,
) (*emptypb.Empty, error) {
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, models.ErrInvalidOrderID.Error())
	}

	err = s.darkStoreService.TakeStock(ctx, orderID, toDomainStockItems(req.GetItems()))
	switch {
	case err == nil:
		return &emptypb.Empty{}, nil
	case errors.Is(err, models.ErrInsufficientStock):
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, models.ErrInvalidOrderID),
		errors.Is(err, models.ErrEmptyStockItems),
		errors.Is(err, models.ErrInvalidStockItem):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return nil, status.FromContextError(err).Err()
	default:
		return nil, status.Error(codes.Internal, "ошибка списания товаров")
	}
}
