package notification_service_api

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/notification/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/notification/internal/pb/notification_api"
)

type notificationService interface {
	GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

type NotificationServiceAPI struct {
	pb.UnimplementedNotificationServiceServer
	service notificationService
}

func NewNotificationServiceAPI(service notificationService) *NotificationServiceAPI {
	return &NotificationServiceAPI{service: service}
}

func (handler *NotificationServiceAPI) GetNotifications(ctx context.Context, request *pbmodels.EventsRequest) (*pb.GetNotificationsResponse, error) {
	notifications, err := handler.service.GetNotifications(ctx, request.GetTicketId())
	if err != nil {
		return nil, responseError(err)
	}

	response := &pb.GetNotificationsResponse{Notifications: make([]*pbmodels.Notification, 0, len(notifications))}
	for _, notification := range notifications {
		response.Notifications = append(response.Notifications, &pbmodels.Notification{
			Id:        notification.ID,
			EventId:   notification.EventID,
			TicketId:  notification.TicketID,
			Message:   notification.Message,
			CreatedAt: timestamppb.New(notification.CreatedAt),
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
