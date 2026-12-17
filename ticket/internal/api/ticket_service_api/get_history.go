package ticket_service_api

import (
	"context"

	historypb "github.com/Sssanchous/ticket-system/ticket/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

// история может быть пустой, пока сервис истории читает событие из kafka
func (handler *TicketServiceAPI) GetHistory(ctx context.Context, request *pb.TicketRequest) (*historypb.GetHistoryResponse, error) {
	history, err := handler.service.GetHistory(ctx, request.GetId())
	if err != nil {
		return nil, responseError(err)
	}

	response := &historypb.GetHistoryResponse{History: make([]*pbmodels.HistoryEntry, 0, len(history))}
	for _, entry := range history {
		response.History = append(response.History, &pbmodels.HistoryEntry{
			Id:        entry.ID,
			EventId:   entry.EventID,
			TicketId:  entry.TicketID,
			OldStatus: entry.OldStatus,
			NewStatus: entry.NewStatus,
			CreatedAt: eventTimestamp(entry.CreatedAt),
		})
	}
	return response, nil
}
