package bootstrap

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"darkstore/config"
	"darkstore/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) (*pgstorage.PGStorage, error) {
	connectionString := fmt.Sprintf(
		"postgres://%s@%s:%d/%s?sslmode=%s",
		url.UserPassword(cfg.Database.Username, cfg.Database.Password),
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	storage, err := pgstorage.NewPGStorage(ctx, connectionString)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации PostgreSQL: %w", err)
	}

	return storage, nil
}
