package ticketService

import (
	"errors"
	"strings"
	"testing"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	"github.com/Sssanchous/ticket-system/ticket/internal/services/ticketService/mocks"
)

func TestCreateTicketRejectsInvalidTitle(test *testing.T) {
	service := NewTicketService(nil, nil, nil, nil)
	for _, title := range []string{" \t", strings.Repeat("я", 201)} {
		_, err := service.CreateTicket(test.Context(), title, "")
		if !errors.Is(err, models.ErrInvalidTitle) {
			test.Errorf("CreateTicket with %d runes returned %v", len([]rune(title)), err)
		}
	}
}

func TestCreateTicketTrimsTitleAndDescription(test *testing.T) {
	storage := mocks.NewTicketStorage(test)
	service := NewTicketService(storage, nil, nil, nil)
	title := strings.Repeat("я", 200)
	storage.EXPECT().CreateTicket(test.Context(), title, "Кабинет 42").Return(models.Ticket{Title: title, Description: "Кабинет 42"}, nil).Once()
	ticket, err := service.CreateTicket(test.Context(), " "+title+" ", "  Кабинет 42  ")
	if err != nil {
		test.Fatal(err)
	}
	if ticket.Title != title || ticket.Description != "Кабинет 42" {
		test.Fatalf("unexpected ticket text: %+v", ticket)
	}
}

func TestGetTicketRejectsInvalidID(test *testing.T) {
	_, err := NewTicketService(nil, nil, nil, nil).GetTicket(test.Context(), 0)
	if !errors.Is(err, models.ErrInvalidID) {
		test.Fatalf("GetTicket returned %v", err)
	}
}

func TestListTickets(t *testing.T) {
	storage := mocks.NewTicketStorage(t)
	storage.EXPECT().ListTickets(t.Context()).Return([]models.Ticket{{ID: 42}}, nil).Once()
	tickets, err := NewTicketService(storage, nil, nil, nil).ListTickets(t.Context())
	if err != nil || len(tickets) != 1 || tickets[0].ID != 42 {
		t.Fatalf("ListTickets: %+v, %v", tickets, err)
	}
}

func TestGetTicketReadsClosedTicketFromCache(t *testing.T) {
	storage := mocks.NewTicketStorage(t)
	cache := mocks.NewTicketCache(t)
	closed := models.Ticket{ID: 42, Status: models.StatusClosed}
	cache.EXPECT().GetCachedTicket(t.Context(), int64(42)).Return(closed, true, nil).Once()

	ticket, err := NewTicketService(storage, cache, nil, nil).GetTicket(t.Context(), 42)
	if err != nil || ticket != closed {
		t.Fatalf("GetTicket: %+v, %v", ticket, err)
	}
}

func TestGetTicketReadsActiveTicketFromStorage(t *testing.T) {
	storage := mocks.NewTicketStorage(t)
	cache := mocks.NewTicketCache(t)
	stale := models.Ticket{ID: 42, Status: models.StatusNew}
	active := models.Ticket{ID: 42, Status: models.StatusInProgress}
	cache.EXPECT().GetCachedTicket(t.Context(), int64(42)).Return(stale, true, nil).Once()
	storage.EXPECT().GetTicket(t.Context(), int64(42)).Return(active, nil).Once()

	ticket, err := NewTicketService(storage, cache, nil, nil).GetTicket(t.Context(), 42)
	if err != nil || ticket != active {
		t.Fatalf("GetTicket: %+v, %v", ticket, err)
	}
}

func TestGetTicketReturnsStoredTicket(t *testing.T) {
	closed := models.Ticket{ID: 42, Status: models.StatusClosed}
	failure := errors.New("Redis unavailable")
	for _, tc := range []struct {
		name              string
		readErr, writeErr error
	}{
		{"cache miss", nil, nil},
		{"read failure", failure, nil},
		{"write failure", nil, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage := mocks.NewTicketStorage(t)
			cache := mocks.NewTicketCache(t)
			cache.EXPECT().GetCachedTicket(t.Context(), int64(42)).Return(models.Ticket{}, false, tc.readErr).Once()
			storage.EXPECT().GetTicket(t.Context(), int64(42)).Return(closed, nil).Once()
			if tc.readErr == nil {
				cache.EXPECT().CacheTicket(t.Context(), closed).Return(tc.writeErr).Once()
			}

			ticket, err := NewTicketService(storage, cache, nil, nil).GetTicket(t.Context(), 42)
			if err != nil || ticket != closed {
				t.Fatalf("GetTicket: %+v, %v", ticket, err)
			}
		})
	}
}

func TestGetTicketWithoutCache(t *testing.T) {
	storage := mocks.NewTicketStorage(t)
	closed := models.Ticket{ID: 42, Status: models.StatusClosed}
	storage.EXPECT().GetTicket(t.Context(), int64(42)).Return(closed, nil).Once()
	ticket, err := NewTicketService(storage, nil, nil, nil).GetTicket(t.Context(), 42)
	if err != nil || ticket != closed {
		t.Fatalf("GetTicket: %+v, %v", ticket, err)
	}
}

func TestGetTicketReportsMissingTicket(t *testing.T) {
	for _, readErr := range []error{nil, errors.New("Redis unavailable")} {
		storage := mocks.NewTicketStorage(t)
		cache := mocks.NewTicketCache(t)
		cache.EXPECT().GetCachedTicket(t.Context(), int64(42)).Return(models.Ticket{}, false, readErr).Once()
		storage.EXPECT().GetTicket(t.Context(), int64(42)).Return(models.Ticket{}, models.ErrNotFound).Once()
		if _, err := NewTicketService(storage, cache, nil, nil).GetTicket(t.Context(), 42); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("GetTicket: %v", err)
		}
	}
}

func TestChangeTicketStatusRejectsInvalidID(test *testing.T) {
	_, err := NewTicketService(nil, nil, nil, nil).ChangeTicketStatus(test.Context(), -1, models.StatusClosed)
	if !errors.Is(err, models.ErrInvalidID) {
		test.Fatalf("ChangeTicketStatus returned %v", err)
	}
}

func TestChangeTicketStatusRejectsUnknownStatus(test *testing.T) {
	_, err := NewTicketService(nil, nil, nil, nil).ChangeTicketStatus(test.Context(), 42, "unknown")
	if !errors.Is(err, models.ErrInvalidStatus) {
		test.Fatalf("ChangeTicketStatus returned %v", err)
	}
}

func TestChangeTicketStatusPassesExpectedStatus(t *testing.T) {
	for _, tc := range []struct{ previous, next string }{
		{"", "new"},
		{"new", "in_progress"},
		{"in_progress", "closed"},
	} {
		storage := mocks.NewTicketStorage(t)
		storage.EXPECT().ChangeTicketStatus(t.Context(), int64(42), tc.previous, tc.next).Return(models.Ticket{ID: 42, Status: tc.next}, nil).Once()
		service := NewTicketService(storage, nil, nil, nil)
		ticket, err := service.ChangeTicketStatus(t.Context(), 42, tc.next)
		if err != nil || ticket.ID != 42 || ticket.Status != tc.next {
			t.Errorf("status %q: ticket=%+v err=%v", tc.next, ticket, err)
		}
	}
}

func TestPreviousTicketStatus(t *testing.T) {
	for _, tc := range []struct {
		status   string
		previous string
		allowed  bool
	}{
		{models.StatusNew, "", false},
		{models.StatusInProgress, models.StatusNew, true},
		{models.StatusClosed, models.StatusInProgress, true},
		{"unknown", "", false},
	} {
		previous, allowed := previousTicketStatus(tc.status)
		if previous != tc.previous || allowed != tc.allowed {
			t.Errorf("previousTicketStatus(%q) = %q, %t", tc.status, previous, allowed)
		}
	}
}

func TestValidateTicketID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if err := validateTicketID(id); !errors.Is(err, models.ErrInvalidID) {
			t.Errorf("id %d: unexpected error %v", id, err)
		}
	}
	if err := validateTicketID(1); err != nil {
		t.Fatal(err)
	}
}

func TestMissingTicketStopsBeforeRemoteCalls(t *testing.T) {
	storage := mocks.NewTicketStorage(t)
	storage.EXPECT().GetTicket(t.Context(), int64(99)).Return(models.Ticket{}, models.ErrNotFound).Twice()
	service := NewTicketService(storage, nil, mocks.NewHistoryClient(t), mocks.NewNotificationClient(t))
	if _, err := service.GetHistory(t.Context(), 99); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("history: %v", err)
	}
	if _, err := service.GetNotifications(t.Context(), 99); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("notifications: %v", err)
	}
}

func TestRemoteCallsUseCachedTicket(t *testing.T) {
	cache := mocks.NewTicketCache(t)
	history := mocks.NewHistoryClient(t)
	notifications := mocks.NewNotificationClient(t)
	ticket := models.Ticket{ID: 42, Status: models.StatusClosed}
	cache.EXPECT().GetCachedTicket(t.Context(), ticket.ID).Return(ticket, true, nil).Twice()
	history.EXPECT().GetHistory(t.Context(), ticket.ID).Return([]models.HistoryEntry{{EventID: 7}}, nil).Once()
	failure := errors.New("notifications unavailable")
	notifications.EXPECT().GetNotifications(t.Context(), ticket.ID).Return(nil, failure).Once()

	service := NewTicketService(mocks.NewTicketStorage(t), cache, history, notifications)
	records, err := service.GetHistory(t.Context(), ticket.ID)
	if err != nil || len(records) != 1 || records[0].EventID != 7 {
		t.Fatalf("history: %+v, %v", records, err)
	}
	if _, err := service.GetNotifications(t.Context(), ticket.ID); !errors.Is(err, failure) {
		t.Fatalf("notifications: %v", err)
	}
}
