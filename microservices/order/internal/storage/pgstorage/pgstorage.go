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
		return nil, fmt.Errorf("ошибка создания соединения: %w", err)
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
    CREATE TABLE IF NOT EXISTS orders (
		id              uuid PRIMARY KEY,
		user_id         text NOT NULL,
		status          text NOT NULL CHECK (
			status IN (
				'created',
				'confirmed',
				'delivering',
				'delivered',
				'cancelled'
			)
		),
		address         text NOT NULL,
		items_total     numeric(10,2) NOT NULL CHECK (items_total >= 0),
		idempotency_key text NOT NULL,
		created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS orders_user_created_idx
    ON orders (user_id, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS orders_user_idem_idx
    ON orders (user_id, idempotency_key);

CREATE TABLE IF NOT EXISTS order_items (
    order_id uuid NOT NULL REFERENCES orders(id),
    sku      text NOT NULL,
    name     text NOT NULL,
    price    numeric(10,2) NOT NULL CHECK (price >= 0),
    qty      int NOT NULL CHECK (qty > 0),

    PRIMARY KEY (order_id, sku)
);

CREATE TABLE IF NOT EXISTS outbox (
    id         bigserial PRIMARY KEY,
    event_id   uuid NOT NULL UNIQUE,
    order_id   uuid NOT NULL,
    type       text NOT NULL,
    payload    jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at    timestamptz
);

CREATE INDEX IF NOT EXISTS outbox_pending_idx
    ON outbox (id)
    WHERE sent_at IS NULL;
    `

	_, err := s.pool.Exec(ctx, sql)
	if err != nil {
		return err
	}

	return nil
}
