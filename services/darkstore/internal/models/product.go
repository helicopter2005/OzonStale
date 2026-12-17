package models

type Product struct {
	SKU      string
	Name     string
	Category string
	Price    float64
	Quantity int
	IsActive bool
}

type ProductFilter struct {
	SKUs     []string
	Category string
}

func (p Product) IsAvailable() bool {
	return p.IsActive && p.Quantity > 0
}
