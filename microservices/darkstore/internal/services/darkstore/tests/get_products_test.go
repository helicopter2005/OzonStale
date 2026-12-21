package tests

import (
	"errors"

	"darkstore/internal/models"
)

func (s *DarkstoreServiceSuite) TestGetProductsSuccess() {
	filter := models.ProductFilter{
		Category: "Молочные продукты",
	}

	expected := []*models.Product{
		{
			SKU:      "milk-001",
			Name:     "Молоко",
			Category: "Молочные продукты",
			Price:    89.90,
			Quantity: 10,
			IsActive: true,
		},
	}

	s.cache.EXPECT().
		GetCategory(s.ctx, filter.Category).
		Return(nil, nil).
		Once()

	s.cache.EXPECT().
		SetCategory(s.ctx, filter.Category, []*models.CachedProduct{
			{
				SKU:      "milk-001",
				Name:     "Молоко",
				Category: "Молочные продукты",
				Price:    89.90,
			},
		}).
		Return(nil).
		Once()

	s.storage.EXPECT().GetProducts(s.ctx, filter).Return(expected, nil)

	products, err := s.service.GetProducts(s.ctx, filter)

	s.Require().NoError(err)
	s.Require().Equal(expected, products)
}

func (s *DarkstoreServiceSuite) TestGetProductsStorageError() {
	filter := models.ProductFilter{SKUs: []string{"milk-001"}}
	wantErr := errors.New("хранилище недоступно")

	s.storage.EXPECT().
		GetProducts(s.ctx, filter).
		Return(nil, wantErr).
		Once()

	products, err := s.service.GetProducts(s.ctx, filter)

	s.Require().ErrorIs(err, wantErr)
	s.Require().Nil(products)
}
