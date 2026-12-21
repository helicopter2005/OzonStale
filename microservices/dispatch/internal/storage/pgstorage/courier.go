package pgstorage

import (
	"context"
	"fmt"

	"dispatch/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (s *PGStorage) CreateCourier(ctx context.Context, name string) (*models.Courier, error) {
	query, args, err := s.insertCourierQuery(name).ToSql()
	if err != nil {
		return nil, err
	}
	var c models.Courier
	if err := s.pool.QueryRow(ctx, query, args...).Scan(&c.ID, &c.Name, &c.Status); err != nil {
		return nil, fmt.Errorf("создание курьера: %w", err)
	}
	return &c, nil
}

func (s *PGStorage) insertCourierQuery(name string) squirrel.Sqlizer {
	return squirrel.Insert("couriers").Columns("id", "name").Values(uuid.New(), name).
		Suffix("RETURNING id, name, status").PlaceholderFormat(squirrel.Dollar)
}

func (s *PGStorage) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, status FROM couriers ORDER BY name, id")
	if err != nil {
		return nil, fmt.Errorf("получение курьеров: %w", err)
	}
	defer rows.Close()
	result := make([]*models.Courier, 0)
	for rows.Next() {
		var c models.Courier
		if err := rows.Scan(&c.ID, &c.Name, &c.Status); err != nil {
			return nil, err
		}
		result = append(result, &c)
	}
	return result, rows.Err()
}
