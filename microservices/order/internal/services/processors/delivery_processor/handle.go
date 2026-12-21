package deliveryprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"order/internal/models"

	"github.com/google/uuid"
)

type service interface {
	ApplyDeliveryEvent(context.Context, uuid.UUID, string) error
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
	if event.EventID == uuid.Nil || event.OccurredAt.IsZero() {
		return fmt.Errorf("некорректное событие %q", event.Type)
	}
	var payload models.DeliveryPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("чтение payload: %w", err)
	}
	if payload.OrderID == uuid.Nil || string(key) != payload.OrderID.String() || payload.DeliveryID == uuid.Nil {
		return fmt.Errorf("некорректные идентификаторы события %s", event.EventID)
	}
	return p.service.ApplyDeliveryEvent(ctx, payload.OrderID, event.Type)
}
