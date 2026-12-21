package models

import (
	"github.com/google/uuid"
	"time"
)

const (
	StatusWaiting    = "waiting"
	StatusDelivering = "delivering"
	StatusDelivered  = "delivered"
)

type Delivery struct {
	ID          uuid.UUID
	OrderID     uuid.UUID
	CourierID   uuid.UUID
	Address     string
	Status      string
	CreatedAt   time.Time
	AssignedAt  *time.Time
	DeliveredAt *time.Time
}
