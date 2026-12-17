package pgstorage

import (
	"context"
	"fmt"

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

// добавляем событие в историю, если записи с таким event_id ещё нет
func (storage HistoryStorage) SaveHistoryEntry(ctx context.Context, entry models.HistoryEntry) error {
	query, args, err := postgres.Insert(historyTable).
		Columns("event_id", "ticket_id", "old_status", "new_status", "created_at").
		Values(entry.EventID, entry.TicketID, entry.OldStatus, entry.NewStatus, entry.CreatedAt).
		Suffix("ON CONFLICT (event_id) DO NOTHING").ToSql()
	if err != nil {
		return fmt.Errorf("build save history entry query: %w", err)
	}
	_, err = storage.database.Exec(ctx, query, args...)
	return err
}
