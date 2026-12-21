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
CREATE TABLE IF NOT EXISTS couriers (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (btrim(name) <> ''),
    status text NOT NULL DEFAULT 'idle' CHECK (status IN ('idle','busy','offline'))
);
CREATE INDEX IF NOT EXISTS couriers_idle_idx ON couriers(id) WHERE status='idle';

CREATE TABLE IF NOT EXISTS deliveries (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL UNIQUE,
    courier_id uuid REFERENCES couriers(id),
    address text NOT NULL,
    status text NOT NULL CHECK (status IN ('waiting','delivering','delivered')),
    created_at timestamptz NOT NULL DEFAULT now(),
    assigned_at timestamptz,
    delivered_at timestamptz
);
CREATE INDEX IF NOT EXISTS deliveries_waiting_idx ON deliveries(created_at,id) WHERE status='waiting';
CREATE UNIQUE INDEX IF NOT EXISTS deliveries_active_idx ON deliveries(courier_id) WHERE status='delivering';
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
