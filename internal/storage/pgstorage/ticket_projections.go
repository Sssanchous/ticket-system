package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"ticket-system/internal/models"
)

type HistoryStorage struct {
	database ticketDB
}

func NewHistoryStorage(ctx context.Context, database ticketDB) (HistoryStorage, error) {
	_, err := database.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS history (
			id BIGSERIAL PRIMARY KEY,
			event_id BIGINT NOT NULL UNIQUE,
			ticket_id BIGINT NOT NULL,
			old_status TEXT NOT NULL,
			new_status TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL
		);
		CREATE INDEX IF NOT EXISTS history_ticket_events ON history (ticket_id, event_id);
	`)
	return HistoryStorage{database: database}, err
}

func (storage HistoryStorage) SaveHistoryEvent(ctx context.Context, event models.TicketEvent) error {
	query, args := postgres.Insert("history").
		Columns("event_id", "ticket_id", "old_status", "new_status", "created_at").
		Values(event.ID, event.TicketID, event.OldStatus, event.NewStatus, event.CreatedAt).
		Suffix("ON CONFLICT (event_id) DO NOTHING").MustSql()
	_, err := storage.database.Exec(ctx, query, args...)
	return err
}

func (storage HistoryStorage) ListTicketHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	query, args := postgres.Select("id", "event_id", "ticket_id", "old_status", "new_status", "created_at").
		From("history").Where(squirrel.Eq{"ticket_id": ticketID}).OrderBy("event_id").MustSql()
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.HistoryEntry])
}

type NotificationStorage struct {
	database ticketDB
}

func NewNotificationStorage(ctx context.Context, database ticketDB) (NotificationStorage, error) {
	_, err := database.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS notifications (
			id BIGSERIAL PRIMARY KEY,
			event_id BIGINT NOT NULL UNIQUE,
			ticket_id BIGINT NOT NULL,
			message TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL
		);
		CREATE INDEX IF NOT EXISTS notification_ticket_events ON notifications (ticket_id, event_id);
	`)
	return NotificationStorage{database: database}, err
}

func (storage NotificationStorage) SaveNotification(ctx context.Context, event models.TicketEvent) error {
	query, args := postgres.Insert("notifications").
		Columns("event_id", "ticket_id", "message", "created_at").
		Values(event.ID, event.TicketID, event.NotificationMessage(), event.CreatedAt).
		Suffix("ON CONFLICT (event_id) DO NOTHING").MustSql()
	_, err := storage.database.Exec(ctx, query, args...)
	return err
}

func (storage NotificationStorage) ListTicketNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	query, args := postgres.Select("id", "event_id", "ticket_id", "message", "created_at").
		From("notifications").Where(squirrel.Eq{"ticket_id": ticketID}).OrderBy("event_id").MustSql()
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Notification])
}
