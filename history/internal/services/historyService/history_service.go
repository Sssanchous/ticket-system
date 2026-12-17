package historyService

import (
	"context"

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

type Storage interface {
	SaveHistoryEntry(ctx context.Context, entry models.HistoryEntry) error
	ListTicketHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
}

type HistoryService struct {
	storage Storage
}

func NewHistoryService(storage Storage) *HistoryService {
	return &HistoryService{storage: storage}
}

func (service *HistoryService) RecordHistory(ctx context.Context, event models.TicketEvent) error {
	if err := ValidateEvent(event); err != nil {
		return err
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

func (service *HistoryService) GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	if err := validateTicketID(ticketID); err != nil {
		return nil, err
	}
	return service.storage.ListTicketHistory(ctx, ticketID)
}
