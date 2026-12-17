package pgstorage

import (
	"time"

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

const (
	historyTable   = "history"
	historyColumns = "id, event_id, ticket_id, old_status, new_status, created_at"
)

type historyRow struct {
	ID        int64     `db:"id"`
	EventID   int64     `db:"event_id"`
	TicketID  int64     `db:"ticket_id"`
	OldStatus string    `db:"old_status"`
	NewStatus string    `db:"new_status"`
	CreatedAt time.Time `db:"created_at"`
}

func (row historyRow) toHistoryEntry() models.HistoryEntry {
	return models.HistoryEntry{
		ID:        row.ID,
		EventID:   row.EventID,
		TicketID:  row.TicketID,
		OldStatus: row.OldStatus,
		NewStatus: row.NewStatus,
		CreatedAt: row.CreatedAt,
	}
}
