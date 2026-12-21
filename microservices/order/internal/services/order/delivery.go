package order

import (
	"context"
	"fmt"
	"order/internal/models"

	"github.com/google/uuid"
)

func (s *Service) ApplyDeliveryEvent(ctx context.Context, id uuid.UUID, eventType string) error {
	var from, to string
	switch eventType {
	case models.EventDeliveryStarted:
		from, to = models.OrderStatusConfirmed, models.OrderStatusDelivering
	case models.EventDeliveryDelivered:
		from, to = models.OrderStatusDelivering, models.OrderStatusDelivered
	default:
		return fmt.Errorf("неизвестное событие доставки %q", eventType)
	}
	changed, err := s.storage.UpdateOrderStatus(ctx, id, from, to)
	if err != nil || changed {
		return err
	}

	status, err := s.storage.GetOrderStatus(ctx, id)
	if err != nil {
		return err
	}
	if status == to || status == models.OrderStatusDelivered {
		return nil
	}

	return fmt.Errorf("заказ %s: недопустимый переход %s → %s", id, status, to)
}
