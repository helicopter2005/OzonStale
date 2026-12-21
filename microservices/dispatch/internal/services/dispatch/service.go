package dispatch

import (
	"context"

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

func (s *Service) Notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Wakeups() <-chan struct{} { return s.wake }
