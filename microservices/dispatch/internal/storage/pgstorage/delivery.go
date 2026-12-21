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

func (s *PGStorage) CreateDelivery(ctx context.Context, orderID uuid.UUID, address string) error {
	query, args, err := s.insertDeliveryQuery(orderID, address).ToSql()
	if err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("создание доставки: %w", err)
	}
	return nil
}

func (s *PGStorage) insertDeliveryQuery(orderID uuid.UUID, address string) squirrel.Sqlizer {
	return squirrel.Insert("deliveries").Columns("id", "order_id", "address", "status").
		Values(uuid.New(), orderID, address, models.StatusWaiting).
		Suffix("ON CONFLICT (order_id) DO NOTHING").PlaceholderFormat(squirrel.Dollar)
}

const deliveryColumns = "id, order_id, courier_id, address, status, created_at, assigned_at, delivered_at"

func scanDelivery(row pgx.Row) (*models.Delivery, error) {
	var d models.Delivery
	err := row.Scan(&d.ID, &d.OrderID, &d.CourierID, &d.Address, &d.Status, &d.CreatedAt, &d.AssignedAt, &d.DeliveredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrDeliveryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("чтение доставки: %w", err)
	}
	return &d, nil
}

func (s *PGStorage) GetCurrentDelivery(ctx context.Context, courierID uuid.UUID) (*models.Delivery, error) {
	return scanDelivery(s.pool.QueryRow(ctx, "SELECT "+deliveryColumns+" FROM deliveries WHERE courier_id=$1 AND status='delivering'", courierID))
}

// Deliver блокирует только доставку назначенного курьера. Повтор не затрагивает его новую работу.
func (s *PGStorage) Deliver(ctx context.Context, courierID, id uuid.UUID) (*models.Delivery, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	d, err := scanDelivery(tx.QueryRow(ctx, "SELECT "+deliveryColumns+" FROM deliveries WHERE id=$1 AND courier_id=$2 FOR UPDATE", id, courierID))
	if err != nil {
		return nil, err
	}
	if d.Status == models.StatusDelivered {
		return d, nil
	}
	if d.Status != models.StatusDelivering {
		return nil, models.ErrDeliveryState
	}
	err = tx.QueryRow(ctx, `UPDATE deliveries SET status='delivered', delivered_at=now()
 WHERE id=$1 AND status='delivering' RETURNING status, delivered_at`, id).Scan(&d.Status, &d.DeliveredAt)
	if err != nil {
		return nil, err
	}
	if err := updateOne(ctx, tx, "UPDATE couriers SET status='idle' WHERE id=$1 AND status='busy'", courierID); err != nil {
		return nil, err
	}
	if err := insertEvent(ctx, tx, models.EventDeliveryDelivered, d.OrderID, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return d, nil
}
