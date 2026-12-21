package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
)

// MarkEventSent сохраняет время первой подтверждённой отправки по id записи outbox
func (s *PGStorage) MarkEventSent(ctx context.Context, id int64) error {
	query, args, err := s.markEventSentQuery(id).ToSql()
	if err != nil {
		return fmt.Errorf("формирование запроса отметки события outbox: %w", err)
	}
	if _, err := s.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("отметка события outbox %d отправленным: %w", id, err)
	}
	return nil
}

func (s *PGStorage) markEventSentQuery(id int64) squirrel.Sqlizer {
	return squirrel.Update("outbox").
		Set("sent_at", squirrel.Expr("NOW()")).
		Where(squirrel.Eq{"id": id, "sent_at": nil}).
		PlaceholderFormat(squirrel.Dollar)
}
