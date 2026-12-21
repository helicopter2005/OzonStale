package grpc

import (
	"context"
	"dispatch/internal/pb/dispatch_api"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func courierFromContext(ctx context.Context) (uuid.UUID, error) {
	values := metadata.ValueFromIncomingContext(ctx, "x-courier-id")
	if len(values) == 1 {
		id, err := uuid.Parse(values[0])
		if err == nil && id != uuid.Nil {
			return id, nil
		}
	}
	return uuid.Nil, status.Error(codes.InvalidArgument, "укажите один X-Courier-ID в формате UUID")
}

func (s *DispatchAPI) GetCurrentDelivery(ctx context.Context, _ *dispatch_api.GetCurrentDeliveryRequest) (*dispatch_api.GetCurrentDeliveryResponse, error) {
	courierID, err := courierFromContext(ctx)
	if err != nil {
		return nil, err
	}
	d, err := s.service.GetCurrentDelivery(ctx, courierID)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &dispatch_api.GetCurrentDeliveryResponse{Delivery: toProtoDelivery(d)}, nil
}

func (s *DispatchAPI) Deliver(ctx context.Context, req *dispatch_api.DeliverRequest) (*dispatch_api.DeliverResponse, error) {
	courierID, err := courierFromContext(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "некорректный UUID доставки")
	}
	d, err := s.service.Deliver(ctx, courierID, id)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &dispatch_api.DeliverResponse{Delivery: toProtoDelivery(d)}, nil
}
