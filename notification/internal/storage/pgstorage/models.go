package pgstorage

import (
	"time"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

const (
	notificationTable   = "notifications"
	notificationColumns = "id, event_id, ticket_id, message, created_at"
)

type notificationRow struct {
	ID        int64     `db:"id"`
	EventID   int64     `db:"event_id"`
	TicketID  int64     `db:"ticket_id"`
	Message   string    `db:"message"`
	CreatedAt time.Time `db:"created_at"`
}

func (row notificationRow) toNotification() models.Notification {
	return models.Notification{
		ID:        row.ID,
		EventID:   row.EventID,
		TicketID:  row.TicketID,
		Message:   row.Message,
		CreatedAt: row.CreatedAt,
	}
}
