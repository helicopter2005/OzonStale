package pgstorage

import (
	"context"

	"order/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) GetOrdersByUserID(ctx context.Context, userID string) ([]*models.Order, error) {
	return s.getOrders(ctx, squirrel.Eq{"orders.user_id": userID})
}
