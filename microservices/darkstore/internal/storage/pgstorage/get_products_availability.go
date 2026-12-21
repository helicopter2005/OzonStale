package pgstorage

import (
	"context"
	"fmt"

	"darkstore/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) GetProductsAvailability(
	ctx context.Context,
	skus []string,
) (map[string]models.ProductAvailability, error) {
	result := make(map[string]models.ProductAvailability, len(skus))

	if len(skus) == 0 {
		return result, nil
	}

	query := s.getProductsAvailabilityQuery(skus)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("ошибка формирования запроса остатков: %w", err)
	}

	rows, err := s.pool.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения остатков: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sku string
		var availability models.ProductAvailability

		err := rows.Scan(
			&sku,
			&availability.Quantity,
			&availability.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения остатков: %w", err)
		}

		result[sku] = availability
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора остатков: %w", err)
	}

	return result, nil
}

func (s *PGStorage) getProductsAvailabilityQuery(
	skus []string,
) squirrel.Sqlizer {
	return squirrel.Select(
		"sku",
		"quantity",
		"is_active",
	).
		From("products").
		Where(squirrel.Eq{"sku": skus}).
		PlaceholderFormat(squirrel.Dollar)
}
