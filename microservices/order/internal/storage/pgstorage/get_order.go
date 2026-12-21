package pgstorage

import (
	"context"
	"fmt"

	"order/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (s *PGStorage) GetOrderByID(ctx context.Context, userID string, orderID uuid.UUID) (*models.Order, error) {
	return s.getOrder(ctx, squirrel.Eq{"orders.user_id": userID, "orders.id": orderID})
}

func (s *PGStorage) GetOrderByIdempotencyKey(ctx context.Context, userID, key string) (*models.Order, error) {
	return s.getOrder(ctx, squirrel.Eq{"orders.user_id": userID, "orders.idempotency_key": key})
}

func (s *PGStorage) getOrder(ctx context.Context, filter squirrel.Eq) (*models.Order, error) {
	orders, err := s.getOrders(ctx, filter)
	if err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return nil, models.ErrOrderNotFound
	}
	return orders[0], nil
}

func (s *PGStorage) getOrdersQuery(filter squirrel.Eq) squirrel.Sqlizer {
	return squirrel.Select("orders.id", "orders.user_id", "orders.status", "orders.address",
		"orders.items_total", "orders.idempotency_key", "orders.created_at",
		"order_items.sku", "order_items.name", "order_items.price", "order_items.qty").
		From("orders").
		Join("order_items ON order_items.order_id = orders.id").
		Where(filter).
		OrderBy("orders.created_at DESC", "orders.id", "order_items.sku").
		PlaceholderFormat(squirrel.Dollar)
}

func (s *PGStorage) getOrders(ctx context.Context, filter squirrel.Eq) ([]*models.Order, error) {
	query, args, err := s.getOrdersQuery(filter).ToSql()
	if err != nil {
		return nil, fmt.Errorf("формирование запроса заказов: %w", err)
	}
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("получение заказов: %w", err)
	}
	defer rows.Close()

	orders := make([]*models.Order, 0)
	var current *models.Order
	for rows.Next() {
		var order models.Order
		var item models.OrderItem
		if err := rows.Scan(&order.ID, &order.UserID, &order.Status, &order.Address,
			&order.ItemsTotal, &order.IdempotencyKey, &order.CreatedAt,
			&item.SKU, &item.Name, &item.Price, &item.Quantity); err != nil {
			return nil, fmt.Errorf("чтение позиции заказа: %w", err)
		}

		if current == nil || current.ID != order.ID {
			current = &order
			orders = append(orders, current)
		}
		current.Items = append(current.Items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебор заказов: %w", err)
	}
	return orders, nil
}
