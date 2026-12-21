package grpc

import (
	"context"
	"dispatch/internal/models"
	"dispatch/internal/pb/dispatch_api"

	"github.com/google/uuid"
)

type dispatchService interface {
	CreateCourier(context.Context, string) (*models.Courier, error)
	ListCouriers(context.Context) ([]*models.Courier, error)
	GetCurrentDelivery(context.Context, uuid.UUID) (*models.Delivery, error)
	Deliver(ctx context.Context, courierID, id uuid.UUID) (*models.Delivery, error)
}

type DispatchAPI struct {
	dispatch_api.UnimplementedDispatchServiceServer
	service dispatchService
}

func NewDispatchServer(service dispatchService) *DispatchAPI { return &DispatchAPI{service: service} }
