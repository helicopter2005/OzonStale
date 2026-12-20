package bootstrap

import (
	"darkstore/internal/services/darkstore"
	"darkstore/internal/storage/pgstorage"
)

func InitDarkStoreService(storage *pgstorage.PGStorage) *darkstore.Service {
	return darkstore.NewService(storage)
}
