package grpc

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func requiredMetadata(ctx context.Context, key string) (string, error) {
	values := metadata.ValueFromIncomingContext(ctx, key)
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return "", status.Errorf(codes.InvalidArgument, "ожидается одно непустое значение %s", key)
	}
	return values[0], nil
}
