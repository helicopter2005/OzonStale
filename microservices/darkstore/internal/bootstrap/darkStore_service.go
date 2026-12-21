package bootstrap

import (
	"darkstore/internal/services/darkstore"
	"darkstore/internal/storage/pgstorage"
	"darkstore/internal/storage/redis"
)

func InitDarkStoreService(storage *pgstorage.PGStorage, cache *redis.RedisStorage) *darkstore.Service {
	return darkstore.NewService(storage, cache)
}
