package notificationService

import (
	"fmt"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

func previousTicketStatus(status string) (string, bool) {
	switch status {
	case models.StatusInProgress:
		return models.StatusNew, true
	case models.StatusClosed:
		return models.StatusInProgress, true
	default:
		return "", false
	}
}

func validateTicketID(id int64) error {
	if id <= 0 {
		return models.ErrInvalidID
	}
	return nil
}

func ValidateEvent(event models.TicketEvent) error {
	if event.ID <= 0 || event.TicketID <= 0 {
		return fmt.Errorf("%w: event_id and ticket_id must be positive", models.ErrInvalidEvent)
	}
	if event.CreatedAt.IsZero() {
		return fmt.Errorf("%w: created_at is required", models.ErrInvalidEvent)
	}
	switch event.Type {
	case models.TicketCreated:
		if event.OldStatus != "" || event.NewStatus != models.StatusNew {
			return fmt.Errorf("%w: ticket creation requires an empty old status and new status %q", models.ErrInvalidEvent, models.StatusNew)
		}
	case models.TicketStatusChanged:
		previousStatus, allowed := previousTicketStatus(event.NewStatus)
		if !allowed || event.OldStatus != previousStatus {
			return fmt.Errorf("%w: transition from %q to %q is not allowed", models.ErrInvalidEvent, event.OldStatus, event.NewStatus)
		}
	default:
		return fmt.Errorf("%w: unknown event type %q", models.ErrInvalidEvent, event.Type)
	}
	return nil
}
