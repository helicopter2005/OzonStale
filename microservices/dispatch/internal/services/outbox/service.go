package outbox

import (
	"context"

	"dispatch/internal/models"

	"github.com/google/uuid"
)

type Storage interface {
	GetPendingEvents(ctx context.Context, limit uint64) ([]*models.OutboxEvent, error)
	MarkEventSent(ctx context.Context, id int64) error
}

type Producer interface {
	Publish(ctx context.Context, orderID uuid.UUID, event *models.Event) error
}

type Service struct {
	storage  Storage
	producer Producer
}

func NewService(storage Storage, producer Producer) *Service {
	return &Service{
		storage:  storage,
		producer: producer,
	}
}
