package bootstrap

import (
	"dispatch/internal/services/dispatch"
	"dispatch/internal/storage/pgstorage"
)

func InitDispatchService(storage *pgstorage.PGStorage) *dispatch.Service {
	return dispatch.NewService(storage)
}
