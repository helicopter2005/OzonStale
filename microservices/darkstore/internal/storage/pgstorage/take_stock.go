package pgstorage

import (
	"context"
	"darkstore/internal/models"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (s *PGStorage) TakeStock(ctx context.Context, orderID uuid.UUID, items []*models.StockItem) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("ошибка начала транзакции: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Регистрируем заказ
	queryText, args, err := s.insertProcessedOrderQuery(orderID).ToSql()
	if err != nil {
		return fmt.Errorf("ошибка формирования запроса регистрации заказа: %w", err)
	}

	result, err := tx.Exec(ctx, queryText, args...)
	if err != nil {
		return fmt.Errorf("ошибка регистрации заказа: %w", err)
	}

	// Заказ уже обработан
	if result.RowsAffected() == 0 {
		return nil
	}

	// Списываем остатки
	for _, item := range items {
		queryText, args, err := s.updateStockQuery(item).ToSql()
		if err != nil {
			return fmt.Errorf("ошибка формирования запроса списания: %w", err)
		}

		result, err := tx.Exec(ctx, queryText, args...)
		if err != nil {
			return fmt.Errorf("ошибка списания товара: %w", err)
		}

		if result.RowsAffected() == 0 {
			return fmt.Errorf("%w: %s", models.ErrInsufficientStock, item.SKU)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ошибка завершения транзакции: %w", err)
	}

	return nil
}

func (s *PGStorage) updateStockQuery(item *models.StockItem) squirrel.Sqlizer {
	return squirrel.Update("products").
		Set("quantity", squirrel.Expr("quantity - ?", item.Quantity)).
		Where(squirrel.Eq{"sku": item.SKU}).
		Where(squirrel.Eq{"is_active": true}).
		Where(squirrel.GtOrEq{"quantity": item.Quantity}).
		PlaceholderFormat(squirrel.Dollar)
}

func (s *PGStorage) insertProcessedOrderQuery(orderID uuid.UUID) squirrel.Sqlizer {
	return squirrel.Insert("processed_orders").
		Columns("order_id").
		Values(orderID).
		Suffix("ON CONFLICT (order_id) DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
}
