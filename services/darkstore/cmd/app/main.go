package main

import (
	"log"

	"darkstore/config"
	"darkstore/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	storage, err := bootstrap.InitPGStorage(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer storage.Close()
	log.Println("PostgreSQL успешно подключен")

}
