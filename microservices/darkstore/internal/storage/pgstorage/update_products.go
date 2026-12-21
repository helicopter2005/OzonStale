package pgstorage

import (
	"context"
	"darkstore/internal/models"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) UpdateProducts(ctx context.Context, products []*models.Product) ([]string, error) {
	if len(products) == 0 {
		return nil, nil
	}

	bySKU := make(map[string]*models.Product, len(products))
	skus := make([]string, 0, len(products))
	for i, product := range products {
		if product == nil || product.SKU == "" {
			return nil, fmt.Errorf("%w: отсутствует SKU по индексу %d", models.ErrInvalidProduct, i)
		}
		if _, exists := bySKU[product.SKU]; exists {
			return nil, fmt.Errorf("%w: повторяющийся SKU %s", models.ErrInvalidProduct, product.SKU)
		}
		bySKU[product.SKU] = product
		skus = append(skus, product.SKU)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("ошибка начала транзакции: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Блокируем строки до обновления, чтобы получить прежние категории этих же товаров.
	query, args, err := squirrel.Select("category").From("products").
		Where(squirrel.Eq{"sku": skus}).
		OrderBy("sku").Suffix("FOR UPDATE").
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("формирование запроса категорий: %w", err)
	}
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("получение прежних категорий: %w", err)
	}
	oldCategories, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("чтение прежних категорий: %w", err)
	}

	for _, sku := range skus {
		product := bySKU[sku]
		queryText, args, err := s.updateProductQuery(product).ToSql()
		if err != nil {
			return nil, fmt.Errorf("ошибка формирования запроса обновления товара: %w", err)
		}

		result, err := tx.Exec(ctx, queryText, args...)
		if err != nil {
			return nil, fmt.Errorf("ошибка обновления товара %s: %w", sku, err)
		}
		if result.RowsAffected() == 0 {
			return nil, fmt.Errorf("%w: %s", models.ErrProductNotFound, sku)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("ошибка завершения транзакции: %w", err)
	}
	return oldCategories, nil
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
