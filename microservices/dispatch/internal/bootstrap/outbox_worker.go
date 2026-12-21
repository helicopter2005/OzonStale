package bootstrap

import (
	"dispatch/config"
	"dispatch/internal/services/outbox"
	"dispatch/internal/worker"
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
