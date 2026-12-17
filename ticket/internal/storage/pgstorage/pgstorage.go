package pgstorage

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

var postgres = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type ticketDB interface {
	Begin(context.Context) (pgx.Tx, error)
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type TicketStorage struct {
	database ticketDB
}

func NewTicketStorage(ctx context.Context, database ticketDB) (TicketStorage, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := database.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS tickets (
			id BIGSERIAL PRIMARY KEY,
			title VARCHAR(200) NOT NULL,
			description TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_progress', 'closed')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS ticket_outbox (
			event_id BIGSERIAL PRIMARY KEY,
			ticket_id BIGINT NOT NULL REFERENCES tickets(id),
			event_type TEXT NOT NULL,
			old_status TEXT NOT NULL,
			new_status TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL
		);
	`)
	return TicketStorage{database: database}, err
}

func scanTicket(row pgx.Row) (models.Ticket, error) {
	var ticket ticketRow
	err := row.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &ticket.Status, &ticket.CreatedAt, &ticket.UpdatedAt)
	return ticket.toTicket(), err
}
