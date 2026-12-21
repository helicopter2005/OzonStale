package grpc

import (
	"order/internal/models"
	pbmodels "order/internal/pb/models"
	"order/internal/services/order"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func toDomainOrderItems(items []*pbmodels.CreateOrderItem) []order.CreateOrderItem {
	result := make([]order.CreateOrderItem, 0, len(items))
	for _, item := range items {
		result = append(result, order.CreateOrderItem{SKU: item.GetSku(), Quantity: item.GetQty()})
	}
	return result
}

func toProtoOrder(src *models.Order) *pbmodels.Order {
	items := make([]*pbmodels.OrderItem, 0, len(src.Items))
	for _, item := range src.Items {
		items = append(items, &pbmodels.OrderItem{
			Sku:   item.SKU,
			Name:  item.Name,
			Price: item.Price.StringFixed(2),
			Qty:   item.Quantity,
		})
	}
	return &pbmodels.Order{
		Id:         src.ID.String(),
		UserId:     src.UserID,
		Status:     src.Status,
		Address:    src.Address,
		ItemsTotal: src.ItemsTotal.StringFixed(2),
		CreatedAt:  timestamppb.New(src.CreatedAt),
		Items:      items,
	}
}

func toProtoOrders(orders []*models.Order) []*pbmodels.Order {
	result := make([]*pbmodels.Order, 0, len(orders))
	for _, o := range orders {
		result = append(result, toProtoOrder(o))
	}
	return result
}
