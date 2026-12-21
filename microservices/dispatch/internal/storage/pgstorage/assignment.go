package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"dispatch/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// AssignNext возвращает false, когда нет свободной пары доставка–курьер
func (s *PGStorage) AssignNext(ctx context.Context) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var id, orderID, courierID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id, order_id FROM deliveries WHERE status='waiting'
 ORDER BY created_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	err = tx.QueryRow(ctx, `SELECT id FROM couriers WHERE status='idle'
 ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&courierID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := updateOne(ctx, tx, `UPDATE deliveries SET courier_id=$2, assigned_at=now(), status='delivering'
 WHERE id=$1 AND status='waiting'`, id, courierID); err != nil {
		return false, err
	}
	if err := updateOne(ctx, tx, "UPDATE couriers SET status='busy' WHERE id=$1 AND status='idle'", courierID); err != nil {
		return false, err
	}
	if err := insertEvent(ctx, tx, models.EventDeliveryStarted, orderID, id); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func updateOne(ctx context.Context, tx pgx.Tx, query string, args ...any) error {
	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return models.ErrDeliveryState
	}
	return nil
}

func insertEvent(ctx context.Context, tx pgx.Tx, eventType string, orderID, deliveryID uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO outbox(event_id,order_id,type,payload)
 VALUES ($1,$2,$3,jsonb_build_object('order_id',$2::uuid,'delivery_id',$4::uuid))`, uuid.New(), orderID, eventType, deliveryID)
	if err != nil {
		return fmt.Errorf("запись %s в outbox: %w", eventType, err)
	}
	return nil
}
