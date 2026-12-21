package bootstrap

import (
	"dispatch/internal/services/dispatch"
	"dispatch/internal/worker"
)

func InitDispatcher(service *dispatch.Service) *worker.Dispatcher {
	return worker.NewDispatcher(service)
}
