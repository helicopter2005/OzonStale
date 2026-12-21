package bootstrap

import (
	"order/internal/services/order"
	processor "order/internal/services/processors/delivery_processor"
)

func InitDeliveryProcessor(s *order.Service) *processor.Processor { return processor.New(s) }
