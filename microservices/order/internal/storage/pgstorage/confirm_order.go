package pgstorage

import (
	"context"
	"fmt"

	"order/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (s *PGStorage) ConfirmOrder(
	ctx context.Context,
	orderID uuid.UUID,
	event *models.Event,
) (bool, error) {
	if event == nil {
		return false, fmt.Errorf("отсутствует событие подтверждения заказа")
	}

	query, args, err := s.updateOrderStatusQuery(
		orderID,
		models.OrderStatusCreated,
		models.OrderStatusConfirmed,
	).ToSql()
	if err != nil {
		return false, fmt.Errorf("формирование запроса подтверждения заказа: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("начало транзакции подтверждения заказа: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("подтверждение заказа: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, nil
	}

	query, args, err = s.insertOutboxQuery(orderID, event).ToSql()
	if err != nil {
		return false, fmt.Errorf("формирование запроса добавления события: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return false, fmt.Errorf("добавление события в outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("фиксация подтверждения заказа: %w", err)
	}

	return true, nil
}

func (s *PGStorage) insertOutboxQuery(
	orderID uuid.UUID,
	event *models.Event,
) squirrel.Sqlizer {
	return squirrel.Insert("outbox").
		Columns(
			"event_id",
			"order_id",
			"type",
			"payload",
			"created_at",
		).
		Values(
			event.EventID,
			orderID,
			event.Type,
			event.Payload,
			event.OccurredAt,
		).
		PlaceholderFormat(squirrel.Dollar)
}
