package redis

import (
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	categoryTTL = 60 * time.Second
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{
		client: client,
	}
}
