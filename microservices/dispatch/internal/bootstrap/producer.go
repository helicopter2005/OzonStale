package bootstrap

import (
	"dispatch/config"
	"dispatch/internal/producer"
	"fmt"
)

func InitKafkaProducer(cfg *config.Config) *producer.Producer {
	address := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)

	return producer.NewProducer(address, cfg.Kafka.DeliveryTopic)
}
