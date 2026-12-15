package api

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	"ticket-system/internal/services/ticketservice"
)

// подбираем код gRPC и сообщение об ошибке для клиента
func Error(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, models.ErrInvalidID), errors.Is(err, ticketservice.ErrInvalidStatus),
		errors.Is(err, ticketservice.ErrInvalidTitle):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrTransition):
		return status.Error(codes.Aborted, models.ErrTransition.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, models.ErrNotFound.Error())
	case errors.Is(err, ticketservice.ErrCache):
		slog.Warn("ticket cache", "error", err)
		return status.Error(codes.Unavailable, ticketservice.ErrCache.Error())
	default:
		slog.Error("ticket storage", "error", err)
		return status.Error(codes.Internal, "storage operation failed")
	}
}
