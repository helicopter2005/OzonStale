package main

import (
	"log"

	"darkstore/config"
	"darkstore/internal/bootstrap"
	"darkstore/internal/storage/redis"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Panicf("Ошибка загрузки конфигурации: %v", err)
	}

	darkStoreStorage := bootstrap.InitPGStorage(cfg)

	redisClient := bootstrap.InitRedis(cfg)
	defer redisClient.Close()

	redisStorage := redis.NewRedisStorage(redisClient)

	darkStoreService := bootstrap.InitDarkStoreService(darkStoreStorage, redisStorage)
	darkStoreAPI := bootstrap.InitDarkStoreAPI(darkStoreService)

	bootstrap.AppRun(*darkStoreAPI, cfg.GRPC.Address)
}
