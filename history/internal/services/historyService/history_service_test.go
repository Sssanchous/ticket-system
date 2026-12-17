package historyService

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/Sssanchous/ticket-system/history/internal/models"
	"github.com/Sssanchous/ticket-system/history/internal/services/historyService/mocks"
)

func TestGetHistoryRejectsInvalidID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if _, err := NewHistoryService(nil).GetHistory(t.Context(), id); !errors.Is(err, models.ErrInvalidID) {
			t.Fatalf("GetHistory(%d): %v", id, err)
		}
	}
}

func TestHistoryFromStatusChange(t *testing.T) {
	storage := mocks.NewStorage(t)
	service := NewHistoryService(storage)
	event := models.TicketEvent{
		ID: 7, TicketID: 42, Type: models.TicketStatusChanged,
		OldStatus: models.StatusNew, NewStatus: models.StatusInProgress, CreatedAt: time.Now(),
	}
	want := models.HistoryEntry{
		EventID: 7, TicketID: 42, OldStatus: "new", NewStatus: "in_progress", CreatedAt: event.CreatedAt,
	}
	storage.EXPECT().SaveHistoryEntry(t.Context(), want).Return(nil).Once()
	storage.EXPECT().ListTicketHistory(t.Context(), int64(42)).Return([]models.HistoryEntry{want}, nil).Once()
	if err := service.RecordHistory(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	entries, err := service.GetHistory(t.Context(), 42)
	if err != nil || len(entries) != 1 || entries[0] != want {
		t.Fatalf("GetHistory: %+v, %v", entries, err)
	}
}

func TestHistoryRejectsInvalidEventsBeforeSaving(t *testing.T) {
	for _, event := range []models.TicketEvent{
		{ID: 7, TicketID: 42, Type: "ticket.unknown", NewStatus: models.StatusNew, CreatedAt: time.Now()},
		{ID: 8, TicketID: 42, Type: models.TicketStatusChanged, OldStatus: models.StatusNew, NewStatus: models.StatusClosed, CreatedAt: time.Now()},
	} {
		storage := mocks.NewStorage(t)
		err := NewHistoryService(storage).RecordHistory(t.Context(), event)
		if !errors.Is(err, models.ErrInvalidEvent) {
			t.Fatalf("invalid event: %v", err)
		}
	}
}

func TestHistoryReturnsStorageErrors(t *testing.T) {
	failure := errors.New("history unavailable")
	storage := mocks.NewStorage(t)
	service := NewHistoryService(storage)
	event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now()}
	storage.EXPECT().SaveHistoryEntry(t.Context(), mock.Anything).Return(failure).Once()
	storage.EXPECT().ListTicketHistory(t.Context(), int64(42)).Return(nil, failure).Once()
	if err := service.RecordHistory(t.Context(), event); !errors.Is(err, failure) {
		t.Fatalf("RecordHistory: %v", err)
	}
	if _, err := service.GetHistory(t.Context(), 42); !errors.Is(err, failure) {
		t.Fatalf("GetHistory: %v", err)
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

func TestValidateEvent(t *testing.T) {
	created := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now()}
	if err := ValidateEvent(created); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*models.TicketEvent){
		"event id":                   func(e *models.TicketEvent) { e.ID = 0 },
		"ticket id":                  func(e *models.TicketEvent) { e.TicketID = -1 },
		"event time":                 func(e *models.TicketEvent) { e.CreatedAt = time.Time{} },
		"event type":                 func(e *models.TicketEvent) { e.Type = "unknown" },
		"creation with old status":   func(e *models.TicketEvent) { e.OldStatus = models.StatusNew },
		"creation with wrong status": func(e *models.TicketEvent) { e.NewStatus = models.StatusClosed },
	} {
		event := created
		change(&event)
		if err := ValidateEvent(event); !errors.Is(err, models.ErrInvalidEvent) {
			t.Errorf("%s: expected invalid event, got %v", name, err)
		}
	}
}

func TestStatusChangeEvents(t *testing.T) {
	for _, tc := range []struct {
		old, next string
		valid     bool
	}{
		{"new", "in_progress", true},
		{"in_progress", "closed", true},
		{"new", "closed", false},
		{"closed", "in_progress", false},
		{"new", "new", false},
		{"in_progress", "in_progress", false},
		{"", "new", false},
		{"new", "unknown", false},
	} {
		event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketStatusChanged,
			OldStatus: tc.old, NewStatus: tc.next, CreatedAt: time.Now()}
		err := ValidateEvent(event)
		if tc.valid && err != nil || !tc.valid && !errors.Is(err, models.ErrInvalidEvent) {
			t.Errorf("%q -> %q: %v", tc.old, tc.next, err)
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
