package main

import (
	"log"

	"order/config"
	"order/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	orderStorage := bootstrap.InitPGStorage(cfg)

	darkstoreClient := bootstrap.InitDarkstoreClient(cfg)
	defer darkstoreClient.Close()

	orderService := bootstrap.InitOrderService(orderStorage, darkstoreClient)
	orderAPI := bootstrap.InitOrderAPI(orderService)
	bootstrap.AppRun(orderAPI, cfg.GRPC.Address)
}
