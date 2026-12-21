package order

import (
	"context"
	"strings"

	"order/internal/models"
)

func (s *Service) ListOrders(ctx context.Context, userID string) ([]*models.Order, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, models.ErrInvalidOrder
	}
	return s.storage.GetOrdersByUserID(ctx, userID)
}
