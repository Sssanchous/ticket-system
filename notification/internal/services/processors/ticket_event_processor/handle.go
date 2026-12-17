package ticketeventprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

type notificationService interface {
	CreateNotification(ctx context.Context, event models.TicketEvent) error
}

type TicketEventProcessor struct {
	service notificationService
}

func NewTicketEventProcessor(service notificationService) *TicketEventProcessor {
	return &TicketEventProcessor{service: service}
}

func (processor *TicketEventProcessor) Handle(ctx context.Context, data []byte) error {
	var event models.TicketEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("%w: decode ticket event: %w", models.ErrInvalidEvent, err)
	}
	return processor.service.CreateNotification(ctx, event)
}
