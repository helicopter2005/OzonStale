package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"dispatch/internal/models"

	"github.com/Masterminds/squirrel"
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
	query, args, err := squirrel.Select("id", "order_id").From("deliveries").
		Where(squirrel.Eq{"status": models.StatusWaiting}).
		OrderBy("created_at", "id").Limit(1).
		Suffix("FOR UPDATE SKIP LOCKED").PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return false, err
	}
	err = tx.QueryRow(ctx, query, args...).Scan(&id, &orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	query, args, err = squirrel.Select("id").From("couriers").
		Where(squirrel.Eq{"status": "idle"}).
		OrderBy("id").Limit(1).
		Suffix("FOR UPDATE SKIP LOCKED").PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return false, err
	}
	err = tx.QueryRow(ctx, query, args...).Scan(&courierID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	assign := squirrel.Update("deliveries").
		Set("courier_id", courierID).
		Set("assigned_at", squirrel.Expr("now()")).
		Set("status", models.StatusDelivering).
		Where(squirrel.Eq{"id": id, "status": models.StatusWaiting})
	if err := updateOne(ctx, tx, assign); err != nil {
		return false, err
	}
	if err := updateOne(ctx, tx, courierStatusQuery(courierID, "idle", "busy")); err != nil {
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

func courierStatusQuery(id uuid.UUID, from, to string) squirrel.UpdateBuilder {
	return squirrel.Update("couriers").Set("status", to).
		Where(squirrel.Eq{"id": id, "status": from})
}

func updateOne(ctx context.Context, tx pgx.Tx, builder squirrel.UpdateBuilder) error {
	query, args, err := builder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}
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
	query, args, err := squirrel.Insert("outbox").
		Columns("event_id", "order_id", "type", "payload").
		Values(uuid.New(), orderID, eventType,
			squirrel.Expr("jsonb_build_object('order_id', ?::uuid, 'delivery_id', ?::uuid)", orderID, deliveryID)).
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("запись %s в outbox: %w", eventType, err)
	}
	return nil
}
