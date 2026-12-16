package ticketapi

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

// проверяем, что обработчик отклоняет запрос без нового статуса
func TestChangeStatusRejectsMissingChange(test *testing.T) {
	handler := Tickets{}
	_, err := handler.ChangeStatus(test.Context(), &pb.ChangeStatusRequest{Id: 42})
	if status.Code(err) != codes.InvalidArgument {
		test.Fatalf("ChangeStatus without a change returned %v", err)
	}
}

// Запросы к сервисам истории и уведомлений должны остановиться до вызова gRPC.
func TestInvalidTicketIDStopsBeforeGRPC(t *testing.T) {
	handler := NewTickets(ticketservice.Service{}, nil, nil)
	req := &pb.TicketRequest{Id: -1}
	if _, err := handler.GetHistory(t.Context(), req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("history: %v", err)
	}
	if _, err := handler.GetNotifications(t.Context(), req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("notifications: %v", err)
	}
}

// Проверяем, что при выдаче списка сохраняются порядок, поля заявки и точность времени.
func TestListTicketsPreservesFields(t *testing.T) {
	created := time.Date(2026, 1, 2, 10, 0, 0, 123456000, time.UTC)
	storage := listStore{tickets: []models.Ticket{
		{ID: 5, Title: "Сеть", Description: "Нет доступа", Status: models.StatusClosed, CreatedAt: created, UpdatedAt: created.Add(time.Minute)},
		{ID: 9, Status: models.StatusNew},
	}}
	handler := NewTickets(ticketservice.New(storage, nil), nil, nil)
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

type listStore struct {
	ticketservice.TicketStorage
	tickets []models.Ticket
}

func (store listStore) ListTickets(context.Context) ([]models.Ticket, error) {
	return store.tickets, nil
}
