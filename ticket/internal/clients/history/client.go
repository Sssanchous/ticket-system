package history

import (
	"context"
	"time"

	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
)

type Client struct {
	api pb.HistoryServiceClient
}

func NewClient(conn grpc.ClientConnInterface) *Client {
	return &Client{api: pb.NewHistoryServiceClient(conn)}
}

func (client *Client) GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	response, err := client.api.GetHistory(ctx, &pbmodels.EventsRequest{TicketId: ticketID})
	if err != nil {
		return nil, err
	}

	entries := make([]models.HistoryEntry, 0, len(response.GetHistory()))
	for _, item := range response.GetHistory() {
		entry := models.HistoryEntry{
			ID:        item.GetId(),
			EventID:   item.GetEventId(),
			TicketID:  item.GetTicketId(),
			OldStatus: item.GetOldStatus(),
			NewStatus: item.GetNewStatus(),
		}
		if item.GetCreatedAt() != nil {
			createdAt := item.GetCreatedAt().AsTime()
			entry.CreatedAt = &createdAt
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
