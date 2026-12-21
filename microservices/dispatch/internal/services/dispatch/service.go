package dispatch

import (
	"context"
	"strings"

	"dispatch/internal/models"

	"github.com/google/uuid"
)

type Storage interface {
	CreateCourier(context.Context, string) (*models.Courier, error)
	ListCouriers(context.Context) ([]*models.Courier, error)
	CreateDelivery(context.Context, uuid.UUID, string) error
	AssignNext(context.Context) (bool, error)
	GetCurrentDelivery(context.Context, uuid.UUID) (*models.Delivery, error)
	Deliver(ctx context.Context, courierID, id uuid.UUID) (*models.Delivery, error)
}

type Service struct {
	storage Storage
	wake    chan struct{}
}

func NewService(storage Storage) *Service {
	return &Service{storage: storage, wake: make(chan struct{}, 1)}
}

// Одного сигнала достаточно: диспетчер назначает все доступные пары.
func (s *Service) Notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Wakeups() <-chan struct{} { return s.wake }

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
