package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// UpdateOrderStatus возвращает false, если заказ отсутствует или статус уже изменился.
func (s *PGStorage) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, expectedStatus, newStatus string) (bool, error) {
	if expectedStatus == newStatus {
		return false, nil
	}
	query, args, err := s.updateOrderStatusQuery(orderID, expectedStatus, newStatus).ToSql()
	if err != nil {
		return false, fmt.Errorf("формирование запроса смены статуса: %w", err)
	}
	result, err := s.pool.Exec(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("изменение статуса заказа %s: %w", orderID, err)
	}
	return result.RowsAffected() == 1, nil
}

func (s *PGStorage) updateOrderStatusQuery(orderID uuid.UUID, expectedStatus, newStatus string) squirrel.Sqlizer {
	return squirrel.Update("orders").
		Set("status", newStatus).
		Where(squirrel.Eq{"id": orderID, "status": expectedStatus}).
		PlaceholderFormat(squirrel.Dollar)
}
