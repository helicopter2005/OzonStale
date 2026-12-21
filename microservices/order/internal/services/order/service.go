package order

import (
	"context"

	"order/internal/models"

	"github.com/google/uuid"
)

type Storage interface {
	GetOrderStatus(ctx context.Context, id uuid.UUID) (string, error)
	CreateOrder(ctx context.Context, order *models.Order) (bool, error)
	GetOrderByID(ctx context.Context, userID string, orderID uuid.UUID) (*models.Order, error)
	GetOrderByIdempotencyKey(ctx context.Context, userID, key string) (*models.Order, error)
	GetOrdersByUserID(ctx context.Context, userID string) ([]*models.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, expectedStatus, newStatus string) (bool, error)
	ConfirmOrder(ctx context.Context, orderID uuid.UUID, event *models.Event) (bool, error)
}

type DarkstoreClient interface {
	GetProducts(ctx context.Context, skus []string) ([]*models.Product, error)
	TakeStock(ctx context.Context, orderID uuid.UUID, items []*models.OrderItem) error
}

type Service struct {
	storage         Storage
	darkstoreClient DarkstoreClient
}

func NewService(storage Storage, darkstoreClient DarkstoreClient) *Service {
	return &Service{
		storage:         storage,
		darkstoreClient: darkstoreClient,
	}
}
