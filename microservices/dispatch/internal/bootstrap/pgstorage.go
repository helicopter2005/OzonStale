package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"dispatch/config"
	"dispatch/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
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
		log.Panicf("Ошибка инициализации БД: %v", err)
	}

	return storage
}
