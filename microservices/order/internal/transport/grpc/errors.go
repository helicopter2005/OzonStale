package grpc

import (
	"context"
	"errors"

	"order/internal/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidOrder):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrOrderNotFound), errors.Is(err, models.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrIdempotencyConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrInsufficientStock):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "запрос отменён")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "истекло время ожидания")
	}

	// Клиент Darkstore оборачивает ошибки RPC. Сохраняем код без внутренних деталей.
	switch code := status.Code(err); code {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled:
		return status.Error(code, "запрос к Darkstore не завершён")
	default:
		return status.Error(codes.Internal, "ошибка обработки заказа")
	}
}
