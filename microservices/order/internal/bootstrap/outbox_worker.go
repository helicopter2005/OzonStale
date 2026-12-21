package bootstrap

import (
	"order/config"
	"order/internal/services/outbox"
	"order/internal/worker"
)

func InitOutboxWorker(
	cfg *config.Config,
	outboxService *outbox.Service,
) *worker.OutboxWorker {
	return worker.NewOutboxWorker(
		outboxService,
		cfg.Outbox.Interval,
		cfg.Outbox.BatchSize,
	)
}
