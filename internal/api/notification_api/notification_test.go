package notificationapi

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
)

type serviceStub struct {
	err error
}

func (service serviceStub) GetNotifications(_ context.Context, ticketID int64) ([]models.Notification, error) {
	return []models.Notification{{TicketID: ticketID, EventID: 7, Message: "Заявка №42 создана"}}, service.err
}

// проверяем текст уведомления и его связь с заявкой и событием
func TestNotificationsReturnMessageForTicket(test *testing.T) {
	handler := NewNotifications(serviceStub{})
	response, err := handler.GetNotifications(test.Context(), &pb.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetNotifications()) != 1 {
		test.Fatalf("notifications for ticket 42: %v, %v", response, err)
	}
	notice := response.Notifications[0]
	if notice.TicketId != 42 || notice.EventId != 7 || notice.Message != "Заявка №42 создана" {
		test.Fatalf("unexpected notification: %v", notice)
	}
}

// при ошибке чтения уведомлений ожидаем код Internal
func TestGetNotificationsReturnsInternalOnStorageFailure(test *testing.T) {
	handler := NewNotifications(serviceStub{err: errors.New("notification database offline")})
	_, err := handler.GetNotifications(test.Context(), &pb.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetNotifications returned %v", err)
	}
}
