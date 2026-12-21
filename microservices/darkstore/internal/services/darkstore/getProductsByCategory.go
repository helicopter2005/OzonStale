package darkstore

import (
	"context"
	"log"

	"darkstore/internal/models"
)

func (s *Service) getProductsByCategory(
	ctx context.Context,
	filter models.ProductFilter,
) ([]*models.Product, error) {
	cachedProducts, err := s.cache.GetCategory(ctx, filter.Category)
	if err != nil {
		log.Printf("Ошибка чтения категории из Redis: %v", err)
	}

	if err == nil && cachedProducts != nil {
		return s.enrichProducts(ctx, cachedProducts)
	}

	products, err := s.storage.GetProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	cachedProducts = make([]*models.CachedProduct, 0, len(products))

	for _, product := range products {
		cachedProducts = append(cachedProducts, &models.CachedProduct{
			SKU:      product.SKU,
			Name:     product.Name,
			Category: product.Category,
			Price:    product.Price,
		})
	}

	if err := s.cache.SetCategory(ctx, filter.Category, cachedProducts); err != nil {
		log.Printf("Ошибка записи категории в Redis: %v", err)
	}

	return products, nil
}
