package models

import "github.com/shopspring/decimal"

type OrderItem struct {
	SKU      string
	Name     string
	Price    decimal.Decimal
	Quantity int32
}
