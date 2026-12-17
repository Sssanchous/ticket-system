package ticket_service_api

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
	service "github.com/Sssanchous/ticket-system/ticket/internal/services/ticketService"
)

func TestChangeStatusRejectsMissingChange(test *testing.T) {
	handler := NewTicketServiceAPI(service.NewTicketService(nil, nil, nil, nil))
	_, err := handler.ChangeStatus(test.Context(), &pb.ChangeStatusRequest{Id: 42})
	if status.Code(err) != codes.InvalidArgument {
		test.Fatalf("ChangeStatus without a change returned %v", err)
	}
}

func TestInvalidTicketIDStopsBeforeGRPC(t *testing.T) {
	handler := NewTicketServiceAPI(service.NewTicketService(nil, nil, nil, nil))
	req := &pb.TicketRequest{Id: -1}
	if _, err := handler.GetHistory(t.Context(), req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("history: %v", err)
	}
	if _, err := handler.GetNotifications(t.Context(), req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("notifications: %v", err)
	}
}

func TestListTicketsPreservesFields(t *testing.T) {
	created := time.Date(2026, 1, 2, 10, 0, 0, 123456000, time.UTC)
	service := serviceStub{tickets: []models.Ticket{
		{ID: 5, Title: "Сеть", Description: "Нет доступа", Status: models.StatusClosed, CreatedAt: created, UpdatedAt: created.Add(time.Minute)},
		{ID: 9, Status: models.StatusNew},
	}}
	handler := NewTicketServiceAPI(service)
	result, err := handler.ListTickets(t.Context(), &pb.ListTicketsRequest{})
	if err != nil || len(result.GetTickets()) != 2 {
		t.Fatalf("list: %v, %v", result, err)
	}
	first := result.Tickets[0]
	if first.Id != 5 || result.Tickets[1].Id != 9 || first.Title != "Сеть" ||
		first.Description != "Нет доступа" || first.Status != models.StatusClosed ||
		!first.CreatedAt.AsTime().Equal(created) || !first.UpdatedAt.AsTime().Equal(created.Add(time.Minute)) {
		t.Fatalf("unexpected tickets: %v", result)
	}
}

type serviceStub struct {
	ticketService
	tickets []models.Ticket
}

func (service serviceStub) ListTickets(context.Context) ([]models.Ticket, error) {
	return service.tickets, nil
}

func TestForbiddenStatusTransitionReturnsConflict(test *testing.T) {
	if code := status.Code(responseError(models.ErrTransition)); code != codes.Aborted {
		test.Fatalf("forbidden status transition returned %v", code)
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
