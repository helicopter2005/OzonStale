package order

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"order/internal/models"
)

func (s *Service) GetOrder(ctx context.Context, userID string, id uuid.UUID) (*models.Order, error) {
	if strings.TrimSpace(userID) == "" || id == uuid.Nil {
		return nil, models.ErrInvalidOrder
	}
	return s.storage.GetOrderByID(ctx, userID, id)
}
