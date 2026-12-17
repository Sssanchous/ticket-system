package pgstorage

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var postgres = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type db interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type NotificationStorage struct {
	database db
}

func NewNotificationStorage(ctx context.Context, database db) (NotificationStorage, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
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
