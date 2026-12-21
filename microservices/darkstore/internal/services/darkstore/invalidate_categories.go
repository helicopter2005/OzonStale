package darkstore

import (
	"context"
	"log"
	"time"

	"darkstore/internal/models"
)

func (s *Service) invalidateCategories(ctx context.Context, products []*models.Product, oldCategories []string) {
	categories := make(map[string]struct{})
	for _, category := range oldCategories {
		categories[category] = struct{}{}
	}
	for _, product := range products {
		categories[product.Category] = struct{}{}
	}

	// После записи в БД завершаем очистку даже при отключении клиента.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	for category := range categories {
		if err := s.cache.DeleteCategory(ctx, category); err != nil {
			log.Printf("Ошибка удаления категории %q из Redis: %v", category, err)
		}
	}
}
