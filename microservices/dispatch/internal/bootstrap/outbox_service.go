package bootstrap

import (
	"dispatch/internal/producer"
	"dispatch/internal/services/outbox"
	"dispatch/internal/storage/pgstorage"
)

func InitOutboxService(
	storage *pgstorage.PGStorage,
	kafkaProducer *producer.Producer,
) *outbox.Service {
	return outbox.NewService(storage, kafkaProducer)
}
