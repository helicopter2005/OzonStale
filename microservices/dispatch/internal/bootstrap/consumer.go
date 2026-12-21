package bootstrap

import (
	"net"
	"strconv"

	"dispatch/config"
	"dispatch/internal/consumer"
	processor "dispatch/internal/services/processors/order_processor"
)

func InitOrderConsumer(cfg *config.Config, p *processor.Processor, notify func()) *consumer.Consumer {
	address := net.JoinHostPort(cfg.Kafka.Host, strconv.Itoa(cfg.Kafka.Port))
	return consumer.NewConsumer(address, cfg.Kafka.OrderTopic, p, notify)
}
