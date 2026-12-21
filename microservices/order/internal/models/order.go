package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	OrderStatusCreated    = "created"
	OrderStatusConfirmed  = "confirmed"
	OrderStatusDelivering = "delivering"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
)

type Order struct {
	ID             uuid.UUID
	UserID         string
	Status         string
	Address        string
	ItemsTotal     decimal.Decimal
	IdempotencyKey string
	CreatedAt      time.Time
	Items          []*OrderItem
}
