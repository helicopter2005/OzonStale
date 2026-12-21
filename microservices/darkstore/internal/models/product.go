package models

import (
	"fmt"
	"math"
)

type Product struct {
	SKU      string
	Name     string
	Category string
	Price    float64
	Quantity int32
	IsActive bool
}

type ProductFilter struct {
	SKUs     []string
	Category string
}

type ProductAvailability struct {
	Quantity int32
	IsActive bool
}

func (p *Product) IsAvailable() bool {
	return p.IsActive && p.Quantity > 0
}

func (p *Product) Validate() error {
	if p == nil {
		return ErrInvalidProduct
	}

	if p.SKU == "" {
		return fmt.Errorf("%w: отсутствует SKU", ErrInvalidProduct)
	}

	if p.Name == "" {
		return fmt.Errorf("%w: отсутствует название", ErrInvalidProduct)
	}

	if p.Category == "" {
		return fmt.Errorf("%w: отсутствует категория", ErrInvalidProduct)
	}

	if p.Price < 0 || math.IsNaN(p.Price) || p.Price > 99999999.99 {
		return fmt.Errorf("%w: некорректная цена", ErrInvalidProduct)
	}

	if p.Quantity < 0 || p.Quantity > math.MaxInt32 {
		return fmt.Errorf("%w: некорректное количество", ErrInvalidProduct)
	}

	return nil
}
