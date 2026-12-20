package main

import (
	"log"

	"darkstore/config"
	"darkstore/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Panicf("Ошибка загрузки конфигурации: %v", err)
	}

	darkStoreStorage := bootstrap.InitPGStorage(cfg)
	darkStoreService := bootstrap.InitDarkStoreService(darkStoreStorage)
	darkStoreAPI := bootstrap.InitDarkStoreAPI(darkStoreService)

	bootstrap.AppRun(*darkStoreAPI, cfg.GRPC.Address)

}
