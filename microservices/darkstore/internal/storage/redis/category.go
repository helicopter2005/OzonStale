package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"darkstore/internal/models"

	"github.com/redis/go-redis/v9"
)

func categoryKey(category string) string {
	return "catalog:category:" + category
}

func (s *RedisStorage) SetCategory(
	ctx context.Context,
	category string,
	products []*models.CachedProduct,
) error {
	data, err := json.Marshal(products)
	if err != nil {
		return fmt.Errorf("сериализация категории: %w", err)
	}

	err = s.client.Set(ctx, categoryKey(category), data, categoryTTL).Err()
	if err != nil {
		return fmt.Errorf("запись категории в Redis: %w", err)
	}

	return nil
}

func (s *RedisStorage) GetCategory(
	ctx context.Context,
	category string,
) ([]*models.CachedProduct, error) {
	data, err := s.client.Get(ctx, categoryKey(category)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("получение категории из Redis: %w", err)
	}

	var products []*models.CachedProduct

	if err := json.Unmarshal(data, &products); err != nil {
		return nil, fmt.Errorf("десериализация категории: %w", err)
	}

	return products, nil
}

func (s *RedisStorage) DeleteCategory(
	ctx context.Context,
	category string,
) error {
	err := s.client.Del(ctx, categoryKey(category)).Err()
	if err != nil {
		return fmt.Errorf("удаление категории из Redis: %w", err)
	}

	return nil
}
