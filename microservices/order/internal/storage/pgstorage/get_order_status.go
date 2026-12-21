package pgstorage

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"order/internal/models"
)

func (s *PGStorage) GetOrderStatus(ctx context.Context, id uuid.UUID) (string, error) {
	var status string
	err := s.pool.QueryRow(ctx, "SELECT status FROM orders WHERE id=$1", id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrOrderNotFound
	}
	return status, err
}
