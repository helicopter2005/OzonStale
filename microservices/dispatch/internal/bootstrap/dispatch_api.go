package bootstrap

import (
	"dispatch/internal/services/dispatch"
	api "dispatch/internal/transport/grpc"
)

func InitDispatchAPI(service *dispatch.Service) *api.DispatchAPI {
	return api.NewDispatchServer(service)
}
