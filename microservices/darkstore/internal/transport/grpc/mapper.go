package grpc

import (
	"darkstore/internal/models"
	pbmodels "darkstore/internal/pb/models"
)

func toDomainProducts(products []*pbmodels.ProductInput) []*models.Product {
	result := make([]*models.Product, 0, len(products))

	for _, product := range products {
		result = append(result, &models.Product{
			SKU:      product.GetSku(),
			Name:     product.GetName(),
			Category: product.GetCategory(),
			Price:    product.GetPrice(),
			Quantity: product.GetQuantity(),
			IsActive: product.GetIsActive(),
		})
	}

	return result
}

func toProtoProducts(products []*models.Product) []*pbmodels.Product {
	result := make([]*pbmodels.Product, 0, len(products))

	for _, product := range products {
		result = append(result, &pbmodels.Product{
			Sku:       product.SKU,
			Name:      product.Name,
			Category:  product.Category,
			Price:     product.Price,
			Quantity:  product.Quantity,
			Available: product.IsAvailable(),
		})
	}

	return result
}

func toDomainStockItems(items []*pbmodels.StockItem) []*models.StockItem {
	result := make([]*models.StockItem, 0, len(items))

	for _, item := range items {
		result = append(result, &models.StockItem{
			SKU:      item.GetSku(),
			Quantity: item.GetQuantity(),
		})
	}

	return result
}
