package pgstorage

import (
	"context"
	"darkstore/internal/models"
	"fmt"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) AddProducts(ctx context.Context, products []*models.Product) error {
	if len(products) == 0 {
		return nil
	}

	for i, product := range products {
		if product == nil || product.SKU == "" {
			return fmt.Errorf("%w: отсутствует SKU по индексу %d", models.ErrInvalidProduct, i)
		}
	}

	queryText, args, err := s.addProductsQuery(products).ToSql()
	if err != nil {
		return fmt.Errorf("ошибка формирования запроса добавления товаров: %w", err)
	}

	if _, err := s.pool.Exec(ctx, queryText, args...); err != nil {
		return fmt.Errorf("ошибка добавления товаров: %w", err)
	}
	return nil
}

func (s *PGStorage) addProductsQuery(products []*models.Product) squirrel.Sqlizer {
	query := squirrel.Insert("products").
		Columns("sku", "name", "category", "price", "quantity", "is_active").
		Suffix("ON CONFLICT (sku) DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
	for _, product := range products {
		query = query.Values(product.SKU, product.Name, product.Category,
			product.Price, product.Quantity, product.IsActive)
	}
	return query
}
