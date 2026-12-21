package pgstorage

import (
	"context"
	"fmt"

	"dispatch/internal/models"

	"github.com/Masterminds/squirrel"
)

// GetPendingEvents возвращает неотправленные события в порядке возрастания id.
func (s *PGStorage) GetPendingEvents(ctx context.Context, limit uint64) ([]*models.OutboxEvent, error) {
	query, args, err := s.getPendingEventsQuery(limit).ToSql()
	if err != nil {
		return nil, fmt.Errorf("формирование запроса событий outbox: %w", err)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("получение событий из outbox: %w", err)
	}
	defer rows.Close()

	events := make([]*models.OutboxEvent, 0)
	for rows.Next() {
		var item models.OutboxEvent
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.Event.EventID,
			&item.Event.Type,
			&item.Event.Payload,
			&item.Event.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("чтение события из outbox: %w", err)
		}
		events = append(events, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебор событий outbox: %w", err)
	}
	return events, nil
}

func (s *PGStorage) getPendingEventsQuery(limit uint64) squirrel.Sqlizer {
	return squirrel.Select("id", "order_id", "event_id", "type", "payload", "created_at").
		From("outbox").
		Where(squirrel.Eq{"sent_at": nil}).
		OrderBy("id ASC").
		Limit(limit).
		PlaceholderFormat(squirrel.Dollar)
}
