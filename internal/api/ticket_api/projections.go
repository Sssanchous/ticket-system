package ticketapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
)

type historyService interface {
	GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
}

// обработчик gRPC-запросов на получение истории заявки
type History struct {
	pb.UnimplementedHistoryServiceServer
	service historyService
}

func NewHistory(service historyService) History {
	return History{service: service}
}

// передаём ID заявки из gRPC-запроса сервису истории
func (handler History) GetHistory(ctx context.Context, request *pb.EventsRequest) (*pb.GetHistoryResponse, error) {
	history, err := handler.service.GetHistory(ctx, request.GetTicketId())
	if err != nil {
		return nil, ticketError(err)
	}

	// преобразуем записи истории в формат protobuf
	response := &pb.GetHistoryResponse{History: make([]*pb.HistoryEntry, 0, len(history))}
	for _, entry := range history {
		response.History = append(response.History, &pb.HistoryEntry{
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
		return nil, ticketError(err)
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
