package grpc

import (
	"context"
	"dispatch/internal/pb/dispatch_api"
	pbmodels "dispatch/internal/pb/models"
)

func (s *DispatchAPI) CreateCourier(ctx context.Context, req *dispatch_api.CreateCourierRequest) (*dispatch_api.CreateCourierResponse, error) {
	c, err := s.service.CreateCourier(ctx, req.GetName())
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &dispatch_api.CreateCourierResponse{Courier: toProtoCourier(c)}, nil
}

func (s *DispatchAPI) ListCouriers(ctx context.Context, _ *dispatch_api.ListCouriersRequest) (*dispatch_api.ListCouriersResponse, error) {
	couriers, err := s.service.ListCouriers(ctx)
	if err != nil {
		return nil, toGRPCError(err)
	}
	result := make([]*pbmodels.Courier, 0, len(couriers))
	for _, c := range couriers {
		result = append(result, toProtoCourier(c))
	}
	return &dispatch_api.ListCouriersResponse{Couriers: result}, nil
}
