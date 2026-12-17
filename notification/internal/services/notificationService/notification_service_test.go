package notificationService

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
	"github.com/Sssanchous/ticket-system/notification/internal/services/notificationService/mocks"
)

func TestGetNotificationsRejectsInvalidID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if _, err := NewNotificationService(nil).GetNotifications(t.Context(), id); !errors.Is(err, models.ErrInvalidID) {
			t.Fatalf("GetNotifications(%d): %v", id, err)
		}
	}
}

func TestNotificationFromTicketEvent(t *testing.T) {
	for _, tc := range []struct {
		kind, oldStatus, newStatus, message string
	}{
		{models.TicketCreated, "", "new", "Заявка №42 создана"},
		{models.TicketStatusChanged, "in_progress", "closed", "Статус заявки №42 изменён с in_progress на closed"},
	} {
		storage := mocks.NewStorage(t)
		service := NewNotificationService(storage)
		event := models.TicketEvent{
			ID: 7, TicketID: 42, Type: tc.kind, OldStatus: tc.oldStatus, NewStatus: tc.newStatus, CreatedAt: time.Now(),
		}
		want := models.Notification{EventID: 7, TicketID: 42, Message: tc.message, CreatedAt: event.CreatedAt}
		storage.EXPECT().SaveNotification(t.Context(), want).Return(nil).Once()
		storage.EXPECT().ListTicketNotifications(t.Context(), int64(42)).Return([]models.Notification{want}, nil).Once()
		if err := service.CreateNotification(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		notices, err := service.GetNotifications(t.Context(), 42)
		if err != nil || len(notices) != 1 || notices[0] != want {
			t.Fatalf("%s: %+v, %v", tc.kind, notices, err)
		}
	}
}

func TestNotificationRejectsInvalidEventsBeforeSaving(t *testing.T) {
	for _, event := range []models.TicketEvent{
		{ID: 7, TicketID: 42, Type: "ticket.unknown", NewStatus: models.StatusNew, CreatedAt: time.Now()},
		{ID: 8, TicketID: 42, Type: models.TicketStatusChanged, OldStatus: models.StatusNew, NewStatus: models.StatusClosed, CreatedAt: time.Now()},
	} {
		storage := mocks.NewStorage(t)
		err := NewNotificationService(storage).CreateNotification(t.Context(), event)
		if !errors.Is(err, models.ErrInvalidEvent) {
			t.Fatalf("invalid event: %v", err)
		}
	}
}

func TestNotificationsReturnStorageErrors(t *testing.T) {
	failure := errors.New("notifications unavailable")
	storage := mocks.NewStorage(t)
	service := NewNotificationService(storage)
	event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now()}
	storage.EXPECT().SaveNotification(t.Context(), mock.Anything).Return(failure).Once()
	storage.EXPECT().ListTicketNotifications(t.Context(), int64(42)).Return(nil, failure).Once()
	if err := service.CreateNotification(t.Context(), event); !errors.Is(err, failure) {
		t.Fatalf("CreateNotification: %v", err)
	}
	if _, err := service.GetNotifications(t.Context(), 42); !errors.Is(err, failure) {
		t.Fatalf("GetNotifications: %v", err)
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
