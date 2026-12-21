package main

import (
	"context"
	"log"
	"sync"

	"order/config"
	"order/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	orderStorage := bootstrap.InitPGStorage(cfg)
	defer orderStorage.Close()

	darkstoreClient := bootstrap.InitDarkstoreClient(cfg)
	defer darkstoreClient.Close()

	kafkaProducer := bootstrap.InitKafkaProducer(cfg)
	defer kafkaProducer.Close()

	orderService := bootstrap.InitOrderService(orderStorage, darkstoreClient)
	orderAPI := bootstrap.InitOrderAPI(orderService)

	outboxService := bootstrap.InitOutboxService(orderStorage, kafkaProducer)
	outboxWorker := bootstrap.InitOutboxWorker(cfg, outboxService)

	ctx, cancel := context.WithCancel(context.Background())

	deliveryProcessor := bootstrap.InitDeliveryProcessor(orderService)
	deliveryConsumer := bootstrap.InitDeliveryConsumer(cfg, deliveryProcessor)
	var wg sync.WaitGroup
	wg.Go(func() { deliveryConsumer.Consume(ctx) })

	wg.Go(func() {
		outboxWorker.Run(ctx)
	})

	defer func() {
		cancel()
		wg.Wait()
	}()

	bootstrap.AppRun(orderAPI, cfg.GRPC.Address)
}
