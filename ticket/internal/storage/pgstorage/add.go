package pgstorage

import (
	"context"
	"fmt"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

func (storage TicketStorage) CreateTicket(ctx context.Context, title, description string) (models.Ticket, error) {
	query, args, err := postgres.Insert(ticketTable).
		Columns("title", "description").
		Values(title, description).
		Suffix("RETURNING " + ticketColumns).ToSql()
	if err != nil {
		return models.Ticket{}, fmt.Errorf("build create ticket query: %w", err)
	}
	return storage.saveTicketAndEvent(ctx, query, args, models.TicketCreated, "")
}
