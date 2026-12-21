package dispatch

import (
	"context"
	"strings"

	"dispatch/internal/models"
)

func (s *Service) CreateCourier(ctx context.Context, name string) (*models.Courier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, models.ErrInvalidCourier
	}
	c, err := s.storage.CreateCourier(ctx, name)
	if err == nil {
		s.Notify()
	}
	return c, err
}

func (s *Service) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	return s.storage.ListCouriers(ctx)
}
