package history_service_api

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Sssanchous/ticket-system/history/internal/models"
	pb "github.com/Sssanchous/ticket-system/history/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/history/internal/pb/models"
)

type historyService interface {
	GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
}

type HistoryServiceAPI struct {
	pb.UnimplementedHistoryServiceServer
	service historyService
}

func NewHistoryServiceAPI(service historyService) *HistoryServiceAPI {
	return &HistoryServiceAPI{service: service}
}

func (handler *HistoryServiceAPI) GetHistory(ctx context.Context, request *pbmodels.EventsRequest) (*pb.GetHistoryResponse, error) {
	history, err := handler.service.GetHistory(ctx, request.GetTicketId())
	if err != nil {
		return nil, responseError(err)
	}

	response := &pb.GetHistoryResponse{History: make([]*pbmodels.HistoryEntry, 0, len(history))}
	for _, entry := range history {
		response.History = append(response.History, &pbmodels.HistoryEntry{
			Id:        entry.ID,
			EventId:   entry.EventID,
			TicketId:  entry.TicketID,
			OldStatus: entry.OldStatus,
			NewStatus: entry.NewStatus,
			CreatedAt: timestamppb.New(entry.CreatedAt),
		})
	}
	return response, nil
}

func responseError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, models.ErrInvalidID):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("storage operation failed", "error", err)
		return status.Error(codes.Internal, "storage operation failed")
	}
}
