package historyapi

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

func (service serviceStub) GetHistory(_ context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	return []models.HistoryEntry{{TicketID: ticketID, EventID: 7, OldStatus: "new", NewStatus: "in_progress"}}, service.err
}

// проверяем, что в ответе есть ID заявки, ID события и оба статуса
func TestHistoryReturnsTicketStatusChange(test *testing.T) {
	handler := NewHistory(serviceStub{})
	response, err := handler.GetHistory(test.Context(), &pb.EventsRequest{TicketId: 42})
	if err != nil || len(response.GetHistory()) != 1 {
		test.Fatalf("history for ticket 42: %v, %v", response, err)
	}
	change := response.History[0]
	if change.TicketId != 42 || change.EventId != 7 || change.OldStatus != "new" || change.NewStatus != "in_progress" {
		test.Fatalf("unexpected status change: %v", change)
	}
}

// при ошибке чтения истории ожидаем код Internal
func TestGetHistoryReturnsInternalOnStorageFailure(test *testing.T) {
	handler := NewHistory(serviceStub{err: errors.New("history database offline")})
	_, err := handler.GetHistory(test.Context(), &pb.EventsRequest{TicketId: 42})
	if status.Code(err) != codes.Internal {
		test.Fatalf("GetHistory returned %v", err)
	}
}
