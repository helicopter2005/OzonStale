package darkstore

import (
	"context"
	"darkstore/internal/models"
)

func (s *Service) UpdateProducts(ctx context.Context, products []*models.Product) error {
	if err := validateProducts(products); err != nil {
		return err
	}

	return s.storage.UpdateProducts(ctx, products)
}
