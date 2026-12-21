package orderprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"dispatch/internal/models"

	"github.com/google/uuid"
)

type service interface {
	CreateDelivery(context.Context, uuid.UUID, string) error
}

type Processor struct {
	service service
}

func New(s service) *Processor {
	return &Processor{service: s}
}

func (p *Processor) Handle(ctx context.Context, key, value []byte) error {
	var event models.Event
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("чтение события: %w", err)
	}
	if event.EventID == uuid.Nil || event.OccurredAt.IsZero() || event.Type != models.EventTypeOrderConfirmed {
		return fmt.Errorf("некорректное событие %q", event.Type)
	}
	var payload models.OrderConfirmedPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("чтение payload: %w", err)
	}
	if payload.OrderID == uuid.Nil || string(key) != payload.OrderID.String() {
		return fmt.Errorf("некорректные идентификаторы события %s", event.EventID)
	}
	return p.service.CreateDelivery(ctx, payload.OrderID, payload.Address)
}
