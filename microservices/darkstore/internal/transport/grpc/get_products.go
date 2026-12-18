package grpc

import (
	"context"

	"darkstore/internal/models"
	"darkstore/internal/pb/darkstore_api"
)

func (s *DarkStoreServer) GetProducts(
	ctx context.Context,
	req *darkstore_api.GetProductsRequest,
) (*darkstore_api.GetProductsResponse, error) {
	filter := models.ProductFilter{
		SKUs:     req.GetSkus(),
		Category: req.GetCategory(),
	}

	products, err := s.darkStoreService.GetProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &darkstore_api.GetProductsResponse{
		Products: toProtoProducts(products),
	}, nil
}
