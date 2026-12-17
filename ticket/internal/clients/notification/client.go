package notification

import (
	"context"
	"time"

	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/notification_api"
)

type Client struct {
	api pb.NotificationServiceClient
}

func NewClient(conn grpc.ClientConnInterface) *Client {
	return &Client{api: pb.NewNotificationServiceClient(conn)}
}

func (client *Client) GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	response, err := client.api.GetNotifications(ctx, &pbmodels.EventsRequest{TicketId: ticketID})
	if err != nil {
		return nil, err
	}

	entries := make([]models.Notification, 0, len(response.GetNotifications()))
	for _, item := range response.GetNotifications() {
		entry := models.Notification{
			ID:       item.GetId(),
			EventID:  item.GetEventId(),
			TicketID: item.GetTicketId(),
			Message:  item.GetMessage(),
		}
		if item.GetCreatedAt() != nil {
			createdAt := item.GetCreatedAt().AsTime()
			entry.CreatedAt = &createdAt
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
