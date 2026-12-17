package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	pool *pgxpool.Pool
}

func NewPGStorage(ctx context.Context, connectionString string) (*PGStorage, error) {
	pool, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания соединения %w", err)
	}

	storage := &PGStorage{
		pool: pool,
	}

	if err := storage.initTables(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ошибка инициализации таблиц: %w", err)
	}

	return storage, nil
}

func (s *PGStorage) Close() {
	s.pool.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	const sql = `
			CREATE TABLE IF NOT EXISTS products (
				sku       text PRIMARY KEY,
				name      text NOT NULL,
				category  text NOT NULL,
				price     numeric(10,2) NOT NULL CHECK (price >= 0),
				quantity  int NOT NULL DEFAULT 0 CHECK (quantity >= 0),
				is_active bool NOT NULL DEFAULT true
			);
			
			CREATE INDEX IF NOT EXISTS products_active_category_idx
				ON products (category)
				WHERE is_active;
			
			CREATE TABLE IF NOT EXISTS processed_orders (
				order_id uuid PRIMARY KEY
			);`
	_, err := s.pool.Exec(ctx, sql)
	if err != nil {
		return err
	}
	return nil
}
