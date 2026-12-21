package darkstore

import (
	"context"

	"darkstore/internal/models"

	"github.com/google/uuid"
)

type Storage interface {
	GetProducts(ctx context.Context, filter models.ProductFilter) ([]*models.Product, error)
	AddProducts(ctx context.Context, products []*models.Product) error
	UpdateProducts(ctx context.Context, products []*models.Product) ([]string, error)
	TakeStock(ctx context.Context, orderID uuid.UUID, items []*models.StockItem) error
	GetProductsAvailability(ctx context.Context, skus []string) (map[string]models.ProductAvailability, error)
}

type Cache interface {
	GetCategory(ctx context.Context, category string) ([]*models.CachedProduct, error)
	SetCategory(ctx context.Context, category string, products []*models.CachedProduct) error
	DeleteCategory(ctx context.Context, category string) error
}

type Service struct {
	storage Storage
	cache   Cache
}

func NewService(storage Storage, cache Cache) *Service {
	return &Service{
		storage: storage,
		cache:   cache,
	}
}
