package models

import "errors"

var (
	ErrInvalidProduct    = errors.New("некорректный товар")
	ErrInvalidStockItem  = errors.New("некорректная позиция заказа")
	ErrInvalidOrderID    = errors.New("некорректный идентификатор заказа")
	ErrEmptyProducts     = errors.New("пустой список товаров")
	ErrEmptyStockItems   = errors.New("пустой список позиций заказа")
	ErrInsufficientStock = errors.New("недостаточно товара")
	ErrProductNotFound   = errors.New("товар не найден")
)
