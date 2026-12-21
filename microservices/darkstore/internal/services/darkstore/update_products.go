package darkstore

import (
	"context"
	"darkstore/internal/models"
)

func (s *Service) UpdateProducts(ctx context.Context, products []*models.Product) error {
	if err := validateProducts(products); err != nil {
		return err
	}

	oldCategories, err := s.storage.UpdateProducts(ctx, products)
	if err != nil {
		return err
	}
	s.invalidateCategories(ctx, products, oldCategories)
	return nil
}
