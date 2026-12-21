package darkstore

import (
	"context"

	"darkstore/internal/models"
)

func (s *Service) enrichProducts(
	ctx context.Context,
	cachedProducts []*models.CachedProduct,
) ([]*models.Product, error) {
	skus := make([]string, 0, len(cachedProducts))

	for _, product := range cachedProducts {
		skus = append(skus, product.SKU)
	}

	availabilityBySKU, err := s.storage.GetProductsAvailability(ctx, skus)
	if err != nil {
		return nil, err
	}

	products := make([]*models.Product, 0, len(cachedProducts))

	for _, product := range cachedProducts {
		availability, ok := availabilityBySKU[product.SKU]
		if !ok || !availability.IsActive {
			continue
		}

		products = append(products, &models.Product{
			SKU:      product.SKU,
			Name:     product.Name,
			Category: product.Category,
			Price:    product.Price,
			Quantity: availability.Quantity,
			IsActive: availability.IsActive,
		})
	}

	return products, nil
}
