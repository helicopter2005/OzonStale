package models

import "errors"

var (
	ErrInvalidCourier   = errors.New("некорректные данные курьера")
	ErrInvalidDelivery  = errors.New("некорректные данные доставки")
	ErrDeliveryNotFound = errors.New("доставка не найдена")
	ErrDeliveryState    = errors.New("недопустимое состояние доставки")
)
