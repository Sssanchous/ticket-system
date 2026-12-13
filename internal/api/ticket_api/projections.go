package ticketapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

type History struct {
	pb.UnimplementedHistoryServiceServer
	ListTicketHistory func(context.Context, int64) ([]models.HistoryEntry, error)
}

func (handler History) GetHistory(ctx context.Context, request *pb.EventsRequest) (*pb.GetHistoryResponse, error) {
	ticketID := request.GetTicketId()
	if ticketID <= 0 {
		return nil, ticketError(ticketservice.ErrInvalidID)
	}
	history, err := handler.ListTicketHistory(ctx, ticketID)
	if err != nil {
		return nil, ticketError(err)
	}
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

type Notifications struct {
	pb.UnimplementedNotificationServiceServer
	ListTicketNotifications func(context.Context, int64) ([]models.Notification, error)
}

func (handler Notifications) GetNotifications(ctx context.Context, request *pb.EventsRequest) (*pb.GetNotificationsResponse, error) {
	ticketID := request.GetTicketId()
	if ticketID <= 0 {
		return nil, ticketError(ticketservice.ErrInvalidID)
	}
	notifications, err := handler.ListTicketNotifications(ctx, ticketID)
	if err != nil {
		return nil, ticketError(err)
	}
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
