package notificationservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"ticket-system/internal/models"
)

// неверный ID отклоняем до обращения к базе
func TestGetNotificationsRejectsInvalidID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if _, err := New(nil).GetNotifications(t.Context(), id); !errors.Is(err, models.ErrInvalidID) {
			t.Fatalf("GetNotifications(%d): %v", id, err)
		}
	}
}

// проверяем оба варианта текста и привязку уведомления к исходному событию
func TestNotificationFromTicketEvent(t *testing.T) {
	for _, tc := range []struct {
		kind, oldStatus, newStatus, message string
	}{
		{models.TicketCreated, "", "new", "Заявка №42 создана"},
		{models.TicketStatusChanged, "in_progress", "closed", "Статус заявки №42 изменён с in_progress на closed"},
	} {
		service := New(&notificationStub{})
		event := models.TicketEvent{
			ID: 7, TicketID: 42, Type: tc.kind, OldStatus: tc.oldStatus, NewStatus: tc.newStatus, CreatedAt: time.Now(),
		}
		if err := service.HandleTicketEvent(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		want := models.Notification{EventID: 7, TicketID: 42, Message: tc.message, CreatedAt: event.CreatedAt}
		notices, err := service.GetNotifications(t.Context(), 42)
		if err != nil || len(notices) != 1 || notices[0] != want {
			t.Fatalf("%s: %+v, %v", tc.kind, notices, err)
		}
	}
}

// при сбое базы не теряем ошибку сохранения или чтения
func TestNotificationsReturnStorageErrors(t *testing.T) {
	failure := errors.New("notifications unavailable")
	service := New(&notificationStub{err: failure})
	event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now()}
	if err := service.HandleTicketEvent(t.Context(), event); !errors.Is(err, failure) {
		t.Fatalf("HandleTicketEvent: %v", err)
	}
	if _, err := service.GetNotifications(t.Context(), 42); !errors.Is(err, failure) {
		t.Fatalf("GetNotifications: %v", err)
	}
}

type notificationStub struct {
	notice models.Notification
	err    error
}

func (s *notificationStub) SaveNotification(_ context.Context, notice models.Notification) error {
	s.notice = notice
	return s.err
}

func (s *notificationStub) ListTicketNotifications(_ context.Context, id int64) ([]models.Notification, error) {
	if s.err != nil || id != s.notice.TicketID {
		return nil, s.err
	}
	return []models.Notification{s.notice}, nil
}
