package pgstorage

import (
	"time"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

const (
	ticketTable   = "tickets"
	ticketColumns = "id, title, description, status, created_at, updated_at"
	outboxTable   = "ticket_outbox"
	outboxColumns = "event_id, ticket_id, event_type, old_status, new_status, created_at"
)

type ticketRow struct {
	ID          int64     `db:"id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (row ticketRow) toTicket() models.Ticket {
	return models.Ticket{
		ID:          row.ID,
		Title:       row.Title,
		Description: row.Description,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

type outboxRow struct {
	EventID   int64     `db:"event_id"`
	TicketID  int64     `db:"ticket_id"`
	EventType string    `db:"event_type"`
	OldStatus string    `db:"old_status"`
	NewStatus string    `db:"new_status"`
	CreatedAt time.Time `db:"created_at"`
}

func (row outboxRow) toTicketEvent() models.TicketEvent {
	return models.TicketEvent{
		ID:        row.EventID,
		TicketID:  row.TicketID,
		Type:      row.EventType,
		OldStatus: row.OldStatus,
		NewStatus: row.NewStatus,
		CreatedAt: row.CreatedAt,
	}
}
