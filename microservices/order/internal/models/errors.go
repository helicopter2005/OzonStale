package models

import "errors"

var (
	ErrInvalidOrder        = errors.New("некорректный запрос заказа")
	ErrIdempotencyConflict = errors.New("ключ уже использован для другого заказа")
	ErrProductNotFound     = errors.New("товар не найден")
	ErrOrderNotFound       = errors.New("заказ не найден")
	ErrInsufficientStock   = errors.New("недостаточно товара")
)
