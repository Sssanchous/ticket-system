package models

import "time"

const (
	TicketCreated       = "ticket.created"
	TicketStatusChanged = "ticket.status_changed"
	TicketEventsTopic   = "ticket.events"
)

type TicketEvent struct {
	ID        int64     `json:"event_id"`
	TicketID  int64     `json:"ticket_id"`
	Type      string    `json:"type"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	CreatedAt time.Time `json:"created_at"`
}
