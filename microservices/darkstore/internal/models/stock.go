package models

import "fmt"

type StockItem struct {
	SKU      string
	Quantity int32
}

func (s *StockItem) Validate() error {
	if s == nil {
		return ErrInvalidStockItem
	}

	if s.SKU == "" {
		return fmt.Errorf("%w: отсутствует SKU", ErrInvalidStockItem)
	}

	if s.Quantity <= 0 {
		return fmt.Errorf("%w: количество должно быть больше нуля", ErrInvalidStockItem)
	}

	return nil
}
