package bootstrap

import (
	"fmt"
	"order/config"
	"order/internal/producer"
)

func InitKafkaProducer(cfg *config.Config) *producer.Producer {
	address := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)

	return producer.NewProducer(address, cfg.Kafka.OrderTopic)
}
