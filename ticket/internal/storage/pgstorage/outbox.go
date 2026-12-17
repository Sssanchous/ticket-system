package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

// заявка и событие для kafka сохраняются в одной транзакции
func (storage TicketStorage) saveTicketAndEvent(ctx context.Context, ticketQuery string, ticketArgs []any, eventType, oldStatus string) (models.Ticket, error) {
	transaction, err := storage.database.Begin(ctx)
	if err != nil {
		return models.Ticket{}, err
	}
	defer transaction.Rollback(ctx)

	ticket, err := scanTicket(transaction.QueryRow(ctx, ticketQuery, ticketArgs...))
	if err != nil {
		return models.Ticket{}, err
	}

	eventQuery, eventArgs, err := postgres.Insert(outboxTable).
		Columns("ticket_id", "event_type", "old_status", "new_status", "created_at").
		Values(ticket.ID, eventType, oldStatus, ticket.Status, ticket.UpdatedAt).ToSql()
	if err != nil {
		return models.Ticket{}, fmt.Errorf("build insert outbox event query: %w", err)
	}
	if _, err := transaction.Exec(ctx, eventQuery, eventArgs...); err != nil {
		return models.Ticket{}, err
	}

	return ticket, transaction.Commit(ctx)
}

func (storage TicketStorage) NextTicketEvent(ctx context.Context) (models.TicketEvent, bool, error) {
	query, args, err := postgres.Select(outboxColumns).
		From(outboxTable).OrderBy("event_id").Limit(1).ToSql()
	if err != nil {
		return models.TicketEvent{}, false, fmt.Errorf("build next ticket event query: %w", err)
	}

	var event outboxRow
	err = storage.database.QueryRow(ctx, query, args...).Scan(
		&event.EventID, &event.TicketID, &event.EventType, &event.OldStatus, &event.NewStatus, &event.CreatedAt)

	// если очередь пуста, возвращаем false без ошибки
	if errors.Is(err, pgx.ErrNoRows) {
		return models.TicketEvent{}, false, nil
	}
	if err != nil {
		return models.TicketEvent{}, false, err
	}
	return event.toTicketEvent(), true, nil
}

func (storage TicketStorage) DeleteTicketEvent(ctx context.Context, eventID int64) error {
	query, args, err := postgres.Delete(outboxTable).Where(squirrel.Eq{"event_id": eventID}).ToSql()
	if err != nil {
		return fmt.Errorf("build delete ticket event query: %w", err)
	}
	_, err = storage.database.Exec(ctx, query, args...)
	return err
}
