package dispatch

import (
	"context"
	"strings"

	"dispatch/internal/models"

	"github.com/google/uuid"
)

func (s *Service) CreateDelivery(ctx context.Context, id uuid.UUID, address string) error {
	if id == uuid.Nil || strings.TrimSpace(address) == "" {
		return models.ErrInvalidDelivery
	}
	return s.storage.CreateDelivery(ctx, id, address)
}

func (s *Service) AssignNext(ctx context.Context) (bool, error) {
	return s.storage.AssignNext(ctx)
}

func (s *Service) GetCurrentDelivery(ctx context.Context, courierID uuid.UUID) (*models.Delivery, error) {
	if courierID == uuid.Nil {
		return nil, models.ErrInvalidCourier
	}
	return s.storage.GetCurrentDelivery(ctx, courierID)
}

func (s *Service) Deliver(ctx context.Context, courierID, id uuid.UUID) (*models.Delivery, error) {
	if courierID == uuid.Nil || id == uuid.Nil {
		return nil, models.ErrInvalidDelivery
	}
	d, err := s.storage.Deliver(ctx, courierID, id)
	if err == nil {
		s.Notify()
	}
	return d, err
}
