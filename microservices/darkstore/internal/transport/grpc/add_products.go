package grpc

import (
	"context"

	"darkstore/internal/pb/darkstore_api"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *DarkStoreServer) AddProducts(
	ctx context.Context,
	req *darkstore_api.AddProductsRequest,
) (*emptypb.Empty, error) {
	products := toDomainProducts(req.GetProducts())

	err := s.darkStoreService.AddProducts(ctx, products)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil

}
