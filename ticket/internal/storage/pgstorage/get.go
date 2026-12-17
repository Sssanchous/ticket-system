package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

func (storage TicketStorage) ListTickets(ctx context.Context) ([]models.Ticket, error) {
	query, args, err := postgres.Select(ticketColumns).From(ticketTable).OrderBy("id").ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list tickets query: %w", err)
	}
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Ticket, error) {
		record, err := pgx.RowToStructByName[ticketRow](row)
		if err != nil {
			return models.Ticket{}, err
		}
		return record.toTicket(), nil
	})
}

func (storage TicketStorage) GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error) {
	query, args, err := postgres.Select(ticketColumns).From(ticketTable).
		Where(squirrel.Eq{"id": ticketID}).ToSql()
	if err != nil {
		return models.Ticket{}, fmt.Errorf("build get ticket query: %w", err)
	}
	ticket, err := scanTicket(storage.database.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, models.ErrNotFound
	}
	return ticket, err
}
