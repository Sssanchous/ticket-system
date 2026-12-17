package ticketeventprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

type historyService interface {
	RecordHistory(ctx context.Context, event models.TicketEvent) error
}

type TicketEventProcessor struct {
	service historyService
}

func NewTicketEventProcessor(service historyService) *TicketEventProcessor {
	return &TicketEventProcessor{service: service}
}

func (processor *TicketEventProcessor) Handle(ctx context.Context, data []byte) error {
	var event models.TicketEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("%w: decode ticket event: %w", models.ErrInvalidEvent, err)
	}
	return processor.service.RecordHistory(ctx, event)
}
