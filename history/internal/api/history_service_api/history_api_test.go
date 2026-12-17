package history_service_api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Sssanchous/ticket-system/history/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/history/internal/pb/models"
)

type serviceStub struct {
	err error
}

func (service serviceStub) GetHistory(_ context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	return []models.HistoryEntry{{TicketID: ticketID, EventID: 7, OldStatus: "new", NewStatus: "in_progress"}}, service.err
}

func TestHistoryReturnsTicketStatusChange(test *testing.T) {
	handler := NewHistoryServiceAPI(serviceStub{})
	response, err := handler.GetHistory(test.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetHistory()) != 1 {
		test.Fatalf("history for ticket 42: %v, %v", response, err)
	}
	change := response.History[0]
	if change.TicketId != 42 || change.EventId != 7 || change.OldStatus != "new" || change.NewStatus != "in_progress" {
		test.Fatalf("unexpected status change: %v", change)
	}
}

func TestGetHistoryReturnsServiceError(test *testing.T) {
	failure := errors.New("history database offline")
	handler := NewHistoryServiceAPI(serviceStub{err: failure})
	_, err := handler.GetHistory(test.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetHistory returned %v", err)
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
