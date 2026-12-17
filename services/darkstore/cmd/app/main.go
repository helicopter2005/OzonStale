package main

import (
	"darkstore/config"
	"fmt"
	"log"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Ошибка: невалидный конфиг, %v", err))
	}

	log.Printf("DB: %s", cfg.Database.DBName)

}
