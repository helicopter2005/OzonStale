package darkstore

import (
	"context"

	"darkstore/internal/models"

	"github.com/google/uuid"
)

func (s *Service) TakeStock(
	ctx context.Context,
	orderID uuid.UUID,
	items []*models.StockItem,
) error {
	if orderID == uuid.Nil {
		return models.ErrInvalidOrderID
	}

	if len(items) == 0 {
		return models.ErrEmptyStockItems
	}

	for _, item := range items {
		if err := item.Validate(); err != nil {
			return err
		}
	}

	return s.storage.TakeStock(ctx, orderID, items)
}
