package darkstore

import "darkstore/internal/models"

func validateProducts(products []*models.Product) error {
	if len(products) == 0 {
		return models.ErrEmptyProducts
	}

	for _, product := range products {
		if err := product.Validate(); err != nil {
			return err
		}
	}

	return nil
}
