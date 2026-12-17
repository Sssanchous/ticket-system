package notification_service_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/notification/internal/pb/models"
)

type serviceStub struct {
	err error
}

func (service serviceStub) GetNotifications(_ context.Context, ticketID int64) ([]models.Notification, error) {
	return []models.Notification{{TicketID: ticketID, EventID: 7, Message: "Заявка №42 создана"}}, service.err
}

func TestNotificationsReturnMessageForTicket(test *testing.T) {
	handler := NewNotificationServiceAPI(serviceStub{})
	response, err := handler.GetNotifications(test.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetNotifications()) != 1 {
		test.Fatalf("notifications for ticket 42: %v, %v", response, err)
	}
	notice := response.Notifications[0]
	if notice.TicketId != 42 || notice.EventId != 7 || notice.Message != "Заявка №42 создана" {
		test.Fatalf("unexpected notification: %v", notice)
	}
}

func TestGetNotificationsReturnsServiceError(test *testing.T) {
	failure := errors.New("notification database offline")
	handler := NewNotificationServiceAPI(serviceStub{err: failure})
	_, err := handler.GetNotifications(test.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetNotifications returned %v", err)
	}
}

func TestTicketErrorPreservesRequestDeadline(test *testing.T) {
	if code := status.Code(responseError(context.DeadlineExceeded)); code != codes.DeadlineExceeded {
		test.Fatalf("request deadline returned %v", code)
	}
}

func TestServerHidesInternalErrors(t *testing.T) {
	internal := errors.New("db host and query details")
	if result := status.Convert(responseError(internal)); result.Code() != codes.Internal || result.Message() != "storage operation failed" {
		t.Fatalf("unexpected response: %v", result)
	}
}

func TestServerKeepsRemoteStatus(t *testing.T) {
	failure := status.Error(codes.Unavailable, "history service unavailable")
	err := responseError(failure)
	if err != failure {
		t.Fatalf("unexpected gRPC error: %v", err)
	}
}
