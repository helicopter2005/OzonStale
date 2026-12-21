package grpc

import (
	"dispatch/internal/models"
	pbmodels "dispatch/internal/pb/models"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoCourier(c *models.Courier) *pbmodels.Courier {
	return &pbmodels.Courier{Id: c.ID.String(), Name: c.Name, Status: c.Status}
}

func toProtoDelivery(d *models.Delivery) *pbmodels.Delivery {
	result := &pbmodels.Delivery{
		Id: d.ID.String(), OrderId: d.OrderID.String(), CourierId: d.CourierID.String(),
		Address: d.Address, Status: d.Status, CreatedAt: timestamppb.New(d.CreatedAt),
	}
	if d.AssignedAt != nil {
		result.AssignedAt = timestamppb.New(*d.AssignedAt)
	}
	if d.DeliveredAt != nil {
		result.DeliveredAt = timestamppb.New(*d.DeliveredAt)
	}
	return result
}
