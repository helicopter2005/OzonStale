package grpc

import (
	"context"
	"darkstore/internal/pb/darkstore_api"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *DarkStoreAPI) TakeStock(ctx context.Context,
	req *darkstore_api.TakeStockRequest,
) (*emptypb.Empty, error) {
	ts := toDomainStockItems(req.GetItems())
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, err
	}

	err = s.darkStoreService.TakeStock(ctx, orderID, ts)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
