package pgstorage

import (
	"context"
	"fmt"

	"order/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) CreateOrder(ctx context.Context, order *models.Order) (bool, error) {
	if order == nil || len(order.Items) == 0 {
		return false, fmt.Errorf("отсутствует заказ или его позиции")
	}
	for _, item := range order.Items {
		if item == nil {
			return false, fmt.Errorf("пустая позиция заказа")
		}
	}

	query, args, err := s.insertOrderQuery(order).ToSql()
	if err != nil {
		return false, fmt.Errorf("формирование запроса создания заказа: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("начало транзакции: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("создание заказа: %w", err)
	}
	if result.RowsAffected() == 0 {
		return false, nil
	}

	query, args, err = s.insertOrderItemsQuery(order).ToSql()
	if err != nil {
		return false, fmt.Errorf("формирование запроса добавления позиций: %w", err)
	}
	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return false, fmt.Errorf("сохранение позиций заказа: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("фиксация заказа: %w", err)
	}
	return true, nil
}

func (s *PGStorage) insertOrderItemsQuery(order *models.Order) squirrel.Sqlizer {
	query := squirrel.Insert("order_items").
		Columns("order_id", "sku", "name", "price", "qty").
		PlaceholderFormat(squirrel.Dollar)
	for _, item := range order.Items {
		query = query.Values(order.ID, item.SKU, item.Name, item.Price, item.Quantity)
	}
	return query
}

func (s *PGStorage) insertOrderQuery(order *models.Order) squirrel.Sqlizer {
	return squirrel.Insert("orders").
		Columns(
			"id",
			"user_id",
			"status",
			"address",
			"items_total",
			"idempotency_key",
		).
		Values(
			order.ID,
			order.UserID,
			order.Status,
			order.Address,
			order.ItemsTotal,
			order.IdempotencyKey,
		).
		Suffix("ON CONFLICT (user_id, idempotency_key) DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
}
