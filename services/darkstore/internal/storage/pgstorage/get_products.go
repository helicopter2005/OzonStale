package pgstorage

import (
	"context"
	"darkstore/internal/models"
	"fmt"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) GetProducts(ctx context.Context, filter models.ProductFilter) ([]*models.Product, error) {
	query := s.getProductsQuery(filter)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("ошибка формирования запроса: %w", err)
	}

	rows, err := s.pool.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения товаров: %w", err)
	}
	defer rows.Close()

	products := make([]*models.Product, 0)

	for rows.Next() {
		var product models.Product

		if err := rows.Scan(&product.SKU, &product.Name, &product.Category,
			&product.Price, &product.Quantity, &product.IsActive); err != nil {
			return nil, err
		}
		products = append(products, &product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка во время перебора товаров: %w", err)
	}

	return products, nil
}

func (s *PGStorage) getProductsQuery(filter models.ProductFilter) squirrel.Sqlizer {
	query := squirrel.Select(
		"sku",
		"name",
		"category",
		"price",
		"quantity",
		"is_active",
	).
		From("products").
		Where(squirrel.Eq{"is_active": true}).
		PlaceholderFormat(squirrel.Dollar)

	if filter.Category != "" {
		query = query.Where(squirrel.Eq{
			"category": filter.Category,
		})
	}

	if len(filter.SKUs) > 0 {
		query = query.Where(squirrel.Eq{
			"sku": filter.SKUs,
		})
	}

	return query.OrderBy("sku")
}
