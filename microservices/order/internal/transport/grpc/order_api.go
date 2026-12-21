package grpc

import (
	"context"

	"order/internal/models"
	"order/internal/pb/order_api"
	"order/internal/services/order"

	"github.com/google/uuid"
)

type orderService interface {
	CreateOrder(ctx context.Context, req order.CreateOrderRequest) (*models.Order, error)
	GetOrder(ctx context.Context, userID string, id uuid.UUID) (*models.Order, error)
	ListOrders(ctx context.Context, userID string) ([]*models.Order, error)
}

type OrderAPI struct {
	order_api.UnimplementedOrderServiceServer
	orderService orderService
}

func NewOrderServer(service orderService) *OrderAPI {
	return &OrderAPI{orderService: service}
}
