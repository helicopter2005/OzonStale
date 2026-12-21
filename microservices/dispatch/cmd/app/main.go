package main

import (
	"context"
	"log"
	"sync"

	"dispatch/config"
	"dispatch/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("конфигурация Dispatch: %v", err)
	}
	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()
	producer := bootstrap.InitKafkaProducer(cfg)
	defer producer.Close()

	service := bootstrap.InitDispatchService(storage)
	api := bootstrap.InitDispatchAPI(service)
	processor := bootstrap.InitOrderProcessor(service)
	consumer := bootstrap.InitOrderConsumer(cfg, processor, service.Notify)
	dispatcher := bootstrap.InitDispatcher(service)
	outboxService := bootstrap.InitOutboxService(storage, producer)
	outboxWorker := bootstrap.InitOutboxWorker(cfg, outboxService)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Go(func() { consumer.Consume(ctx) })
	wg.Go(func() { dispatcher.Run(ctx) })
	wg.Go(func() { outboxWorker.Run(ctx) })
	defer func() { cancel(); wg.Wait() }()

	bootstrap.AppRun(api, cfg.GRPC.Address)
}
