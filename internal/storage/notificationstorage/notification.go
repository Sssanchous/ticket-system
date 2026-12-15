package notificationstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ticket-system/internal/models"
)

var postgres = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type db interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// хранилище уведомлений в PostgreSQL
type NotificationStorage struct {
	database db
}

// создаём таблицу уведомлений и индекс для поиска по ID заявки
func NewNotificationStorage(ctx context.Context, database db) (NotificationStorage, error) {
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

// сохраняем только одно уведомление на каждый event_id
func (storage NotificationStorage) SaveNotification(ctx context.Context, notification models.Notification) error {
	query, args := postgres.Insert("notifications").
		Columns("event_id", "ticket_id", "message", "created_at").
		Values(notification.EventID, notification.TicketID, notification.Message, notification.CreatedAt).
		Suffix("ON CONFLICT (event_id) DO NOTHING").MustSql()
	_, err := storage.database.Exec(ctx, query, args...)
	return err
}

// получаем уведомления одной заявки по возрастанию event_id
func (storage NotificationStorage) ListTicketNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	query, args := postgres.Select("id", "event_id", "ticket_id", "message", "created_at").
		From("notifications").Where(squirrel.Eq{"ticket_id": ticketID}).OrderBy("event_id").MustSql()
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Notification])
}
