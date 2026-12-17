package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

func (storage TicketStorage) ChangeTicketStatus(ctx context.Context, ticketID int64, previousStatus, newStatus string) (models.Ticket, error) {
	if previousStatus == "" {
		return storage.checkCurrentStatus(ctx, ticketID, newStatus)
	}
	// условие в update защищает от одновременной смены статуса
	query, args, err := postgres.Update(ticketTable).
		Set("status", newStatus).Set("updated_at", squirrel.Expr("clock_timestamp()")).
		Where(squirrel.Eq{"id": ticketID, "status": previousStatus}).
		Suffix("RETURNING " + ticketColumns).ToSql()
	if err != nil {
		return models.Ticket{}, fmt.Errorf("build change ticket status query: %w", err)
	}
	ticket, err := storage.saveTicketAndEvent(ctx, query, args, models.TicketStatusChanged, previousStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.checkCurrentStatus(ctx, ticketID, newStatus)
	}
	return ticket, err
}

// повторный запрос возвращает заявку без второго события
func (storage TicketStorage) checkCurrentStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error) {
	ticket, err := storage.GetTicket(ctx, ticketID)
	if err != nil {
		return models.Ticket{}, err
	}
	if ticket.Status != status {
		return models.Ticket{}, models.ErrTransition
	}
	return ticket, nil
}
