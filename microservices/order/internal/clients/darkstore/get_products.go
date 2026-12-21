package darkstore

import (
	"context"
	"fmt"
	"math"
	"time"

	"order/internal/models"
	"order/internal/pb/darkstore/darkstore_api"

	"github.com/shopspring/decimal"
)

func (c *Client) GetProducts(ctx context.Context, skus []string) ([]*models.Product, error) {
	if len(skus) == 0 {
		return nil, fmt.Errorf("пустой список SKU")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	request := &darkstore_api.GetProductsRequest{
		Skus: skus,
	}

	response, err := c.client.GetProducts(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("получение товаров из Darkstore: %w", err)
	}

	products := make([]*models.Product, 0, len(response.GetProducts()))

	for _, product := range response.GetProducts() {
		price := product.GetPrice()
		if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
			return nil, fmt.Errorf("некорректная цена товара %s", product.GetSku())
		}

		products = append(products, &models.Product{
			SKU:   product.GetSku(),
			Name:  product.GetName(),
			Price: decimal.NewFromFloat(price).Round(2),
		})
	}

	return products, nil
}
