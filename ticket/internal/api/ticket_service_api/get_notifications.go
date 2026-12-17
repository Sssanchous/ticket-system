package ticket_service_api

import (
	"context"

	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	notificationpb "github.com/Sssanchous/ticket-system/ticket/internal/pb/notification_api"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func (handler *TicketServiceAPI) GetNotifications(ctx context.Context, request *pb.TicketRequest) (*notificationpb.GetNotificationsResponse, error) {
	notifications, err := handler.service.GetNotifications(ctx, request.GetId())
	if err != nil {
		return nil, responseError(err)
	}

	response := &notificationpb.GetNotificationsResponse{Notifications: make([]*pbmodels.Notification, 0, len(notifications))}
	for _, notification := range notifications {
		response.Notifications = append(response.Notifications, &pbmodels.Notification{
			Id:        notification.ID,
			EventId:   notification.EventID,
			TicketId:  notification.TicketID,
			Message:   notification.Message,
			CreatedAt: eventTimestamp(notification.CreatedAt),
		})
	}
	return response, nil
}
