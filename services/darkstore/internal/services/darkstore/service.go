package darkstore

import (
	"context"

	"darkstore/internal/models"

	"github.com/google/uuid"
)

type Storage interface {
	GetProducts(ctx context.Context, filter models.ProductFilter) ([]*models.Product, error)
	AddProducts(ctx context.Context, products []*models.Product) error
	UpdateProducts(ctx context.Context, products []*models.Product) error
	TakeStock(ctx context.Context, orderID uuid.UUID, items []*models.StockItem) error
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}
