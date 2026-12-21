package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"order/internal/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateOrderRequest struct {
	UserID         string
	IdempotencyKey string
	Address        string
	Items          []CreateOrderItem
}

type CreateOrderItem struct {
	SKU      string
	Quantity int32
}

func (s *Service) CreateOrder(ctx context.Context, req CreateOrderRequest) (*models.Order, error) {
	req.Address = strings.TrimSpace(req.Address)
	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.IdempotencyKey) == "" || req.Address == "" || len(req.Items) == 0 {
		return nil, models.ErrInvalidOrder
	}
	quantities := make(map[string]int32, len(req.Items))
	for _, item := range req.Items {
		sku := strings.TrimSpace(item.SKU)
		if sku == "" || item.Quantity <= 0 || quantities[sku] > math.MaxInt32-item.Quantity {
			return nil, fmt.Errorf("%w: неверная позиция %q", models.ErrInvalidOrder, sku)
		}
		quantities[sku] += item.Quantity
	}

	order, err := s.storage.GetOrderByIdempotencyKey(ctx, req.UserID, req.IdempotencyKey)
	if errors.Is(err, models.ErrOrderNotFound) {
		order, err = s.saveOrder(ctx, req, quantities)
	}
	if err != nil {
		return nil, err
	}
	if order.Address != req.Address || len(order.Items) != len(quantities) {
		return nil, models.ErrIdempotencyConflict
	}
	for _, item := range order.Items {
		if quantities[item.SKU] != item.Quantity {
			return nil, models.ErrIdempotencyConflict
		}
	}
	if order.Status != models.OrderStatusCreated {
		return orderResult(order)
	}
	return s.CompleteOrder(ctx, order.UserID, order.ID)
}

func (s *Service) saveOrder(ctx context.Context, req CreateOrderRequest, quantities map[string]int32) (*models.Order, error) {
	skus := make([]string, 0, len(quantities))
	for sku := range quantities {
		skus = append(skus, sku)
	}
	slices.Sort(skus)
	products, err := s.darkstoreClient.GetProducts(ctx, skus)
	if err != nil {
		return nil, err
	}
	catalog := make(map[string]*models.Product, len(products))
	for _, p := range products {
		if p == nil || p.Price.IsNegative() || catalog[p.SKU] != nil || quantities[p.SKU] == 0 {
			return nil, fmt.Errorf("некорректный ответ каталога Darkstore")
		}
		catalog[p.SKU] = p
	}
	order := &models.Order{ID: uuid.New(), UserID: req.UserID, Address: req.Address, IdempotencyKey: req.IdempotencyKey, Status: models.OrderStatusCreated}
	for _, sku := range skus {
		p := catalog[sku]
		if p == nil {
			return nil, fmt.Errorf("%w: %s", models.ErrProductNotFound, sku)
		}
		qty := quantities[sku]
		order.Items = append(order.Items, &models.OrderItem{SKU: sku, Name: p.Name, Price: p.Price, Quantity: qty})
		order.ItemsTotal = order.ItemsTotal.Add(p.Price.Mul(decimal.NewFromInt32(qty)))
	}
	if order.ItemsTotal.GreaterThanOrEqual(decimal.NewFromInt(100000000)) {
		return nil, fmt.Errorf("%w: превышена сумма заказа", models.ErrInvalidOrder)
	}
	inserted, err := s.storage.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}
	if !inserted {
		// Параллельный запрос уже сохранил заказ с этим ключом.
		return s.storage.GetOrderByIdempotencyKey(ctx, req.UserID, req.IdempotencyKey)
	}
	return order, nil
}

// CompleteOrder вызывает TakeStock после создания order и orderItems и создает событие в outbox при успехе
func (s *Service) CompleteOrder(ctx context.Context, userID string, id uuid.UUID) (*models.Order, error) {
	order, err := s.GetOrder(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if order.Status != models.OrderStatusCreated {
		return orderResult(order)
	}

	var changed bool
	var next string

	err = s.darkstoreClient.TakeStock(ctx, id, order.Items)

	switch {
	case err == nil:
		event, eventErr := newOrderConfirmedEvent(order)
		if eventErr != nil {
			return nil, eventErr
		}

		next = models.OrderStatusConfirmed
		changed, err = s.storage.ConfirmOrder(ctx, id, event)

	case errors.Is(err, models.ErrInsufficientStock):
		next = models.OrderStatusCancelled
		changed, err = s.storage.UpdateOrderStatus(
			ctx,
			id,
			models.OrderStatusCreated,
			next,
		)

	default:
		return nil, err
	}

	if err != nil {
		return nil, err
	}

	if !changed {
		order, err = s.GetOrder(ctx, userID, id)
		if err != nil {
			return nil, err
		}
	} else {
		order.Status = next
	}

	return orderResult(order)
}

func orderResult(order *models.Order) (*models.Order, error) {
	if order.Status == models.OrderStatusCancelled {
		return order, models.ErrInsufficientStock
	}
	return order, nil
}

// newOrderConfirmedEvent формирует event с его созданием в outbox
func newOrderConfirmedEvent(order *models.Order) (*models.Event, error) {
	payload, err := json.Marshal(models.OrderConfirmedPayload{
		OrderID: order.ID,
		Address: order.Address,
	})
	if err != nil {
		return nil, fmt.Errorf("сериализация события подтверждения заказа: %w", err)
	}

	return &models.Event{
		EventID:    uuid.New(),
		Type:       models.EventTypeOrderConfirmed,
		OccurredAt: time.Now().UTC(),
		Payload:    payload,
	}, nil
}
