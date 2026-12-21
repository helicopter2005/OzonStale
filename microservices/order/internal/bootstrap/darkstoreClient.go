package bootstrap

import (
	"log"

	"order/config"
	"order/internal/clients/darkstore"
)

func InitDarkstoreClient(cfg *config.Config) *darkstore.Client {
	client, err := darkstore.NewClient(cfg.Services.Darkstore.Address)
	if err != nil {
		log.Panicf("Ошибка инициализации клиента Darkstore: %v", err)
	}

	return client
}
