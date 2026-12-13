package ticketservice

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ticket-system/internal/models"
)

func TestCreateTicketRejectsInvalidTitle(test *testing.T) {
	service := Service{}
	for _, title := range []string{" \t", strings.Repeat("я", 201)} {
		_, err := service.CreateTicket(test.Context(), title, "")
		if !errors.Is(err, ErrInvalidTitle) {
			test.Errorf("CreateTicket with %d runes returned %v", len([]rune(title)), err)
		}
	}
}

func TestCreateTicketTrimsTitleAndDescription(test *testing.T) {
	service := New(ticketStorageStub{}, nil)
	title := strings.Repeat("я", 200)
	ticket, err := service.CreateTicket(test.Context(), " "+title+" ", "  Кабинет 42  ")
	if err != nil {
		test.Fatal(err)
	}
	if ticket.Title != title || ticket.Description != "Кабинет 42" {
		test.Fatalf("unexpected ticket text: %+v", ticket)
	}
}

func TestGetTicketRejectsInvalidID(test *testing.T) {
	_, err := (Service{}).GetTicket(test.Context(), 0)
	if !errors.Is(err, ErrInvalidID) {
		test.Fatalf("GetTicket returned %v", err)
	}
}

func TestGetTicketReportsMissingTicket(test *testing.T) {
	service := New(ticketStorageStub{}, ticketCacheStub{})
	_, err := service.GetTicket(test.Context(), 42)
	if !errors.Is(err, models.ErrNotFound) {
		test.Fatalf("GetTicket returned %v", err)
	}
}

func TestGetTicketReadsClosedTicketFromCache(test *testing.T) {
	closedTicket := models.Ticket{ID: 42, Status: models.StatusClosed}
	cache := ticketCacheStub{tickets: map[int64]models.Ticket{42: closedTicket}}
	service := New(ticketStorageStub{}, cache)

	ticket, err := service.GetTicket(test.Context(), 42)
	if err != nil || ticket != closedTicket {
		test.Fatalf("GetTicket returned %+v, %v", ticket, err)
	}
}

func TestGetTicketCachesClosedTicketOnMiss(test *testing.T) {
	closedTicket := models.Ticket{ID: 42, Status: models.StatusClosed}
	cache := ticketCacheStub{tickets: make(map[int64]models.Ticket)}
	service := New(ticketStorageStub{ticket: closedTicket}, cache)

	if _, err := service.GetTicket(test.Context(), 42); err != nil {
		test.Fatal(err)
	}
	if cache.tickets[42] != closedTicket {
		test.Fatalf("cached ticket = %+v", cache.tickets[42])
	}
}

func TestGetTicketReadsActiveTicketFromStorage(test *testing.T) {
	activeTicket := models.Ticket{ID: 42, Status: models.StatusInProgress}
	// В Redis могла остаться запись предыдущей версии приложения.
	cache := ticketCacheStub{tickets: map[int64]models.Ticket{42: {ID: 42, Status: models.StatusNew}}}
	service := New(ticketStorageStub{ticket: activeTicket}, cache)

	ticket, err := service.GetTicket(test.Context(), 42)
	if err != nil || ticket != activeTicket {
		test.Fatalf("GetTicket returned %+v, %v", ticket, err)
	}
	if cache.tickets[42].Status == models.StatusInProgress {
		test.Fatal("an active ticket was written to the cache")
	}
}

func TestGetTicketReportsCacheReadError(test *testing.T) {
	service := New(ticketStorageStub{}, ticketCacheStub{readErr: errors.New("Redis unavailable")})
	_, err := service.GetTicket(test.Context(), 42)
	if !errors.Is(err, ErrCache) {
		test.Fatalf("GetTicket returned %v", err)
	}
}

func TestGetTicketReportsCacheWriteError(test *testing.T) {
	closedTicket := models.Ticket{ID: 42, Status: models.StatusClosed}
	service := New(ticketStorageStub{ticket: closedTicket}, ticketCacheStub{writeErr: errors.New("Redis unavailable")})
	_, err := service.GetTicket(test.Context(), 42)
	if !errors.Is(err, ErrCache) {
		test.Fatalf("GetTicket returned %v", err)
	}
}

func TestChangeTicketStatusRejectsInvalidID(test *testing.T) {
	_, err := (Service{}).ChangeTicketStatus(test.Context(), -1, models.StatusClosed)
	if !errors.Is(err, ErrInvalidID) {
		test.Fatalf("ChangeTicketStatus returned %v", err)
	}
}

func TestChangeTicketStatusRejectsUnknownStatus(test *testing.T) {
	_, err := (Service{}).ChangeTicketStatus(test.Context(), 42, "unknown")
	if !errors.Is(err, ErrInvalidStatus) {
		test.Fatalf("ChangeTicketStatus returned %v", err)
	}
}

type ticketStorageStub struct {
	ticket models.Ticket
}

func (ticketStorageStub) CreateTicket(_ context.Context, title, description string) (models.Ticket, error) {
	return models.Ticket{Title: title, Description: description}, nil
}

func (storage ticketStorageStub) ListTickets(context.Context) ([]models.Ticket, error) {
	return []models.Ticket{storage.ticket}, nil
}

func (storage ticketStorageStub) GetTicket(_ context.Context, ticketID int64) (models.Ticket, error) {
	if ticketID != storage.ticket.ID {
		return models.Ticket{}, models.ErrNotFound
	}
	return storage.ticket, nil
}

func (ticketStorageStub) ChangeTicketStatus(_ context.Context, ticketID int64, status string) (models.Ticket, error) {
	return models.Ticket{ID: ticketID, Status: status}, nil
}

type ticketCacheStub struct {
	tickets  map[int64]models.Ticket
	readErr  error
	writeErr error
}

func (cache ticketCacheStub) GetCachedTicket(_ context.Context, ticketID int64) (models.Ticket, bool, error) {
	ticket, found := cache.tickets[ticketID]
	return ticket, found, cache.readErr
}

func (cache ticketCacheStub) CacheTicket(_ context.Context, ticket models.Ticket) error {
	if cache.writeErr != nil {
		return cache.writeErr
	}
	cache.tickets[ticket.ID] = ticket
	return nil
}
