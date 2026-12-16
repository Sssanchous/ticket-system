package historyservice

import (
	"context"
	"fmt"

	"ticket-system/internal/models"
)

// хранилище принимает готовую запись истории и возвращает историю одной заявки
type Storage interface {
	SaveHistoryEntry(ctx context.Context, entry models.HistoryEntry) error
	ListTicketHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
}

type Service struct {
	storage Storage
}

func New(storage Storage) Service {
	return Service{storage: storage}
}

// проверяем ID перед чтением истории по gRPC
func (service Service) GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	if ticketID <= 0 {
		return nil, models.ErrInvalidID
	}
	return service.storage.ListTicketHistory(ctx, ticketID)
}

// из события Kafka формируем запись о создании заявки или смене статуса
func (service Service) HandleTicketEvent(ctx context.Context, event models.TicketEvent) error {
	if event.ID <= 0 || event.TicketID <= 0 {
		return fmt.Errorf("%w: event_id and ticket_id must be positive", models.ErrInvalidEvent)
	}
	switch event.Type {
	case models.TicketCreated:
		if event.OldStatus != "" || event.NewStatus != models.StatusNew {
			return fmt.Errorf("%w: ticket creation requires an empty old status and new status %q", models.ErrInvalidEvent, models.StatusNew)
		}
	case models.TicketStatusChanged:
		previousStatus, allowed := models.PreviousTicketStatus(event.NewStatus)
		if !allowed || event.OldStatus != previousStatus {
			return fmt.Errorf("%w: transition from %q to %q is not allowed", models.ErrInvalidEvent, event.OldStatus, event.NewStatus)
		}
	default:
		return fmt.Errorf("%w: unknown event type %q", models.ErrInvalidEvent, event.Type)
	}

	entry := models.HistoryEntry{
		EventID:   event.ID,
		TicketID:  event.TicketID,
		OldStatus: event.OldStatus,
		NewStatus: event.NewStatus,
		CreatedAt: event.CreatedAt,
	}
	return service.storage.SaveHistoryEntry(ctx, entry)
}
