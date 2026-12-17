package darkstore

import (
	"context"

	"darkstore/internal/models"
)

func (s *Service) GetProducts(
	ctx context.Context,
	filter models.ProductFilter,
) ([]*models.Product, error) {
	return s.storage.GetProducts(ctx, filter)
}
