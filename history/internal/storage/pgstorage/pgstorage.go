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

type HistoryStorage struct {
	database db
}

func NewHistoryStorage(ctx context.Context, database db) (HistoryStorage, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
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
