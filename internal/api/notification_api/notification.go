package notificationapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"ticket-system/internal/api"
	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
)

type notificationService interface {
	GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

// обработчик gRPC-запросов на получение уведомлений
type Notifications struct {
	pb.UnimplementedNotificationServiceServer
	service notificationService
}

func NewNotifications(service notificationService) Notifications {
	return Notifications{service: service}
}

// передаём ID заявки из gRPC-запроса сервису уведомлений
func (handler Notifications) GetNotifications(ctx context.Context, request *pb.EventsRequest) (*pb.GetNotificationsResponse, error) {
	notifications, err := handler.service.GetNotifications(ctx, request.GetTicketId())
	if err != nil {
		return nil, api.Error(err)
	}

	// преобразуем уведомления в формат protobuf
	response := &pb.GetNotificationsResponse{Notifications: make([]*pb.Notification, 0, len(notifications))}
	for _, notification := range notifications {
		response.Notifications = append(response.Notifications, &pb.Notification{
			Id:        notification.ID,
			EventId:   notification.EventID,
			TicketId:  notification.TicketID,
			Message:   notification.Message,
			CreatedAt: timestamppb.New(notification.CreatedAt),
		})
	}
	return response, nil
}
