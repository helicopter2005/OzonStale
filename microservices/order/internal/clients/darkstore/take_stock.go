package darkstore

import (
	"context"
	"fmt"
	"time"

	"order/internal/models"
	"order/internal/pb/darkstore/darkstore_api"
	pb "order/internal/pb/darkstore/models"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *Client) TakeStock(
	ctx context.Context,
	orderID uuid.UUID,
	items []*models.OrderItem,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	stockItems := make([]*pb.StockItem, 0, len(items))

	for _, item := range items {
		stockItems = append(stockItems, &pb.StockItem{
			Sku:      item.SKU,
			Quantity: item.Quantity,
		})
	}

	request := &darkstore_api.TakeStockRequest{
		OrderId: orderID.String(),
		Items:   stockItems,
	}

	_, err := c.client.TakeStock(ctx, request)

	// В TakeStock этот код используется когда не хватает товара
	if status.Code(err) == codes.FailedPrecondition {
		return models.ErrInsufficientStock
	}
	if err != nil {
		return fmt.Errorf("списание товаров со склада: %w", err)
	}

	return nil
}
