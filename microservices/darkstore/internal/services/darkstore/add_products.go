package darkstore

import (
	"context"
	"darkstore/internal/models"
)

func (s *Service) AddProducts(ctx context.Context, products []*models.Product) error {
	if err := validateProducts(products); err != nil {
		return err
	}

	if err := s.storage.AddProducts(ctx, products); err != nil {
		return err
	}
	s.invalidateCategories(ctx, products, nil)
	return nil
}
