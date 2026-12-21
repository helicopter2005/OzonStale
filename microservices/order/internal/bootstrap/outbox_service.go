package bootstrap

import (
	"order/internal/producer"
	"order/internal/services/outbox"
	"order/internal/storage/pgstorage"
)

func InitOutboxService(
	storage *pgstorage.PGStorage,
	kafkaProducer *producer.Producer,
) *outbox.Service {
	return outbox.NewService(storage, kafkaProducer)
}
