package bootstrap

import (
	"order/internal/services/order"
	api "order/internal/transport/grpc"
)

func InitOrderAPI(orderService *order.Service) *api.OrderAPI {
	return api.NewOrderServer(orderService)
}
