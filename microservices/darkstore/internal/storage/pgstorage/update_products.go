package pgstorage

import (
	"context"
	"darkstore/internal/models"
	"fmt"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) UpdateProducts(ctx context.Context, products []*models.Product) error {
	if len(products) == 0 {
		return nil
	}

	bySKU := make(map[string]*models.Product, len(products))
	skus := make([]string, 0, len(products))
	for i, product := range products {
		if product == nil || product.SKU == "" {
			return fmt.Errorf("%w: отсутствует SKU по индексу %d", models.ErrInvalidProduct, i)
		}
		if _, exists := bySKU[product.SKU]; exists {
			return fmt.Errorf("%w: повторяющийся SKU %s", models.ErrInvalidProduct, product.SKU)
		}
		bySKU[product.SKU] = product
		skus = append(skus, product.SKU)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("ошибка начала транзакции: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	for _, sku := range skus {
		product := bySKU[sku]
		queryText, args, err := s.updateProductQuery(product).ToSql()
		if err != nil {
			return fmt.Errorf("ошибка формирования запроса обновления товара: %w", err)
		}

		result, err := tx.Exec(ctx, queryText, args...)
		if err != nil {
			return fmt.Errorf("ошибка обновления товара %s: %w", sku, err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("%w: %s", models.ErrProductNotFound, sku)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ошибка завершения транзакции: %w", err)
	}
	return nil
}

func (s *PGStorage) updateProductQuery(product *models.Product) squirrel.Sqlizer {
	return squirrel.Update("products").
		Set("name", product.Name).
		Set("category", product.Category).
		Set("price", product.Price).
		Set("quantity", product.Quantity).
		Set("is_active", product.IsActive).
		Where(squirrel.Eq{"sku": product.SKU}).
		PlaceholderFormat(squirrel.Dollar)
}
