package bootstrap

import (
	"net"
	"strconv"

	"order/config"
	"order/internal/consumer"
	processor "order/internal/services/processors/delivery_processor"
)

func InitDeliveryConsumer(cfg *config.Config, p *processor.Processor) *consumer.Consumer {
	address := net.JoinHostPort(cfg.Kafka.Host, strconv.Itoa(cfg.Kafka.Port))
	return consumer.NewConsumer(address, cfg.Kafka.DeliveryTopic, p)
}
