package grpc

import (
	"context"
	"darkstore/internal/pb/darkstore_api"

	"darkstore/internal/models"

	"github.com/google/uuid"
)

type darkStoreService interface {
	GetProducts(ctx context.Context, filter models.ProductFilter) ([]*models.Product, error)
	AddProducts(ctx context.Context, products []*models.Product) error
	UpdateProducts(ctx context.Context, products []*models.Product) error
	TakeStock(ctx context.Context, orderID uuid.UUID, items []*models.StockItem) error
}

type DarkStoreServer struct {
	darkstore_api.UnimplementedDarkStoreServiceServer
	darkStoreService darkStoreService
}

func NewDarkStoreServer(darkStoreService darkStoreService) *DarkStoreServer {
	return &DarkStoreServer{
		darkStoreService: darkStoreService,
	}
}
