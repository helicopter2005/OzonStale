package bootstrap

import (
	"dispatch/internal/services/dispatch"
	processor "dispatch/internal/services/processors/order_processor"
)

func InitOrderProcessor(s *dispatch.Service) *processor.Processor { return processor.New(s) }
