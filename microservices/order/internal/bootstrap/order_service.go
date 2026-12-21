package bootstrap

import (
	"order/internal/clients/darkstore"
	"order/internal/services/order"
	"order/internal/storage/pgstorage"
)

func InitOrderService(storage *pgstorage.PGStorage, client *darkstore.Client) *order.Service {
	return order.NewService(storage, client)
}
