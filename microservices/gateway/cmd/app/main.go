package main

import (
	"context"
	"log"

	"gateway/config"
	"gateway/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gateway, err := bootstrap.InitGateway(ctx, cfg)
	if err != nil {
		log.Printf("Ошибка инициализации Gateway: %v", err)
		return
	}

	router, err := bootstrap.InitRouter(gateway, cfg.Swagger.Paths)
	if err != nil {
		log.Printf("Ошибка инициализации Swagger: %v", err)
		return
	}

	if err := bootstrap.RunHTTPServer(cfg.HTTP.Address, router); err != nil {
		log.Printf("Ошибка запуска Gateway: %v", err)
	}
}
