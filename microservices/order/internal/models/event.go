package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	EventTypeOrderConfirmed = "order.confirmed"
	EventDeliveryStarted    = "delivery.started"
	EventDeliveryDelivered  = "delivery.delivered"
)

type Event struct {
	EventID    uuid.UUID       `json:"event_id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

type OrderConfirmedPayload struct {
	OrderID uuid.UUID `json:"order_id"`
	Address string    `json:"address"`
}

type OutboxEvent struct {
	ID      int64
	OrderID uuid.UUID
	Event   Event
}

type DeliveryPayload struct {
	OrderID    uuid.UUID `json:"order_id"`
	DeliveryID uuid.UUID `json:"delivery_id"`
}
