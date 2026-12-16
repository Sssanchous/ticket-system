package historyservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"ticket-system/internal/models"
)

// неверный ID отклоняем до обращения к базе
func TestGetHistoryRejectsInvalidID(t *testing.T) {
	for _, id := range []int64{0, -1} {
		if _, err := New(nil).GetHistory(t.Context(), id); !errors.Is(err, models.ErrInvalidID) {
			t.Fatalf("GetHistory(%d): %v", id, err)
		}
	}
}

// проверяем сохранение обоих статусов и исходного времени события
func TestHistoryFromStatusChange(t *testing.T) {
	storage := &historyStub{}
	service := New(storage)
	event := models.TicketEvent{
		ID: 7, TicketID: 42, Type: models.TicketStatusChanged,
		OldStatus: models.StatusNew, NewStatus: models.StatusInProgress, CreatedAt: time.Now(),
	}
	if err := service.HandleTicketEvent(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	want := models.HistoryEntry{
		EventID: 7, TicketID: 42, OldStatus: "new", NewStatus: "in_progress", CreatedAt: event.CreatedAt,
	}
	entries, err := service.GetHistory(t.Context(), 42)
	if err != nil || len(entries) != 1 || entries[0] != want {
		t.Fatalf("GetHistory: %+v, %v", entries, err)
	}
}

func TestHistoryRejectsInvalidEventsBeforeSaving(t *testing.T) {
	cases := []struct {
		name  string
		event models.TicketEvent
	}{
		{"event id", models.TicketEvent{TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew}},
		{"ticket id", models.TicketEvent{ID: 7, TicketID: -1, Type: models.TicketCreated, NewStatus: models.StatusNew}},
		{"event type", models.TicketEvent{ID: 7, TicketID: 42, Type: "unknown", NewStatus: models.StatusNew}},
		{"creation with old status", models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, OldStatus: models.StatusNew, NewStatus: models.StatusNew}},
		{"creation with wrong status", models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusClosed}},
		{"unknown status", models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketStatusChanged, OldStatus: models.StatusNew, NewStatus: "unknown"}},
		{"skipped status", models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketStatusChanged, OldStatus: models.StatusNew, NewStatus: models.StatusClosed}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			storage := &historyStub{}
			err := New(storage).HandleTicketEvent(t.Context(), tc.event)
			if !errors.Is(err, models.ErrInvalidEvent) || storage.entry != (models.HistoryEntry{}) {
				t.Fatalf("invalid event: saved %+v, error %v", storage.entry, err)
			}
		})
	}
}

// ошибка записи должна дойти до консюмера, ошибка чтения — до API
func TestHistoryReturnsStorageErrors(t *testing.T) {
	failure := errors.New("history unavailable")
	service := New(&historyStub{err: failure})
	event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now()}
	if err := service.HandleTicketEvent(t.Context(), event); !errors.Is(err, failure) {
		t.Fatalf("HandleTicketEvent: %v", err)
	}
	if _, err := service.GetHistory(t.Context(), 42); !errors.Is(err, failure) {
		t.Fatalf("GetHistory: %v", err)
	}
}

type historyStub struct {
	entry models.HistoryEntry
	err   error
}

func (s *historyStub) SaveHistoryEntry(_ context.Context, entry models.HistoryEntry) error {
	s.entry = entry
	return s.err
}

func (s *historyStub) ListTicketHistory(_ context.Context, id int64) ([]models.HistoryEntry, error) {
	if s.err != nil || id != s.entry.TicketID {
		return nil, s.err
	}
	return []models.HistoryEntry{s.entry}, nil
}
