package grpc

import (
	"context"
	"errors"
	"log"

	"dispatch/internal/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidCourier), errors.Is(err, models.ErrInvalidDelivery):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrDeliveryNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrDeliveryState):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Printf("ошибка Dispatch: %v", err)
		return status.Error(codes.Internal, "ошибка обработки запроса")
	}
}
