package historyservice

import (
	"context"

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
	entry := models.HistoryEntry{
		EventID:   event.ID,
		TicketID:  event.TicketID,
		OldStatus: event.OldStatus,
		NewStatus: event.NewStatus,
		CreatedAt: event.CreatedAt,
	}
	return service.storage.SaveHistoryEntry(ctx, entry)
}
