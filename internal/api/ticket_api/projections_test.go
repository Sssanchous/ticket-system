package ticketapi

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
)

type projectionServiceStub struct {
	err error
}

func (service projectionServiceStub) GetHistory(_ context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	return []models.HistoryEntry{{TicketID: ticketID, EventID: 7, OldStatus: "new", NewStatus: "in_progress"}}, service.err
}

func (service projectionServiceStub) GetNotifications(_ context.Context, ticketID int64) ([]models.Notification, error) {
	return []models.Notification{{TicketID: ticketID, EventID: 7, Message: "Заявка №42 создана"}}, service.err
}

// проверяем, что в ответе есть ID заявки, ID события и оба статуса
func TestHistoryReturnsTicketStatusChange(test *testing.T) {
	handler := NewHistory(projectionServiceStub{})
	response, err := handler.GetHistory(test.Context(), &pb.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetHistory()) != 1 {
		test.Fatalf("history for ticket 42: %v, %v", response, err)
	}
	change := response.History[0]
	if change.TicketId != 42 || change.EventId != 7 || change.OldStatus != "new" || change.NewStatus != "in_progress" {
		test.Fatalf("unexpected status change: %v", change)
	}
}

// проверяем текст уведомления и его связь с заявкой и событием
func TestNotificationsReturnMessageForTicket(test *testing.T) {
	handler := NewNotifications(projectionServiceStub{})
	response, err := handler.GetNotifications(test.Context(), &pb.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetNotifications()) != 1 {
		test.Fatalf("notifications for ticket 42: %v, %v", response, err)
	}
	notice := response.Notifications[0]
	if notice.TicketId != 42 || notice.EventId != 7 || notice.Message != "Заявка №42 создана" {
		test.Fatalf("unexpected notification: %v", notice)
	}
}

// при ошибке чтения истории ожидаем код Internal
func TestGetHistoryReturnsInternalOnStorageFailure(test *testing.T) {
	handler := NewHistory(projectionServiceStub{err: errors.New("history database offline")})
	_, err := handler.GetHistory(test.Context(), &pb.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetHistory returned %v", err)
	}
}

// при ошибке чтения уведомлений ожидаем код Internal
func TestGetNotificationsReturnsInternalOnStorageFailure(test *testing.T) {
	handler := NewNotifications(projectionServiceStub{err: errors.New("notification database offline")})
	_, err := handler.GetNotifications(test.Context(), &pb.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetNotifications returned %v", err)
	}
}
