package outbox

import (
	"context"
	"fmt"
)

func (s *Service) PublishEvents(ctx context.Context, limit uint64) error {
	events, err := s.storage.GetPendingEvents(ctx, limit)
	if err != nil {
		return fmt.Errorf("получение неотправленных событий: %w", err)
	}

	for _, item := range events {
		err = s.producer.Publish(ctx, item.OrderID, &item.Event)
		if err != nil {
			return fmt.Errorf("публикация события %s: %w", item.Event.EventID, err)
		}

		err = s.storage.MarkEventSent(ctx, item.ID)
		if err != nil {
			return fmt.Errorf("отметка события %s отправленным: %w", item.Event.EventID, err)
		}
	}

	return nil
}
