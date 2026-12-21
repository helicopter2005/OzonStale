package worker

import (
	"context"
	"log"
	"time"
)

type outboxService interface {
	PublishEvents(ctx context.Context, limit uint64) error
}

type OutboxWorker struct {
	outboxService outboxService
	interval      time.Duration
	batchSize     uint64
}

func NewOutboxWorker(
	outboxService outboxService,
	interval time.Duration,
	batchSize uint64,
) *OutboxWorker {
	return &OutboxWorker{
		outboxService: outboxService,
		interval:      interval,
		batchSize:     batchSize,
	}
}

func (w *OutboxWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if err := w.outboxService.PublishEvents(ctx, w.batchSize); err != nil {
				log.Printf("Ошибка публикации событий outbox: %v", err)
			}
		}
	}
}
