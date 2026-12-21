package darkstore

import (
	"context"

	"darkstore/internal/models"
)

func (s *Service) GetProducts(
	ctx context.Context,
	filter models.ProductFilter,
) ([]*models.Product, error) {
	if filter.Category != "" && len(filter.SKUs) == 0 {
		return s.getProductsByCategory(ctx, filter)
	}

	return s.storage.GetProducts(ctx, filter)
}
