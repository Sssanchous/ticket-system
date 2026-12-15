package ticketstorage

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ticket-system/internal/models"
)

var postgres = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// читаем столбцы в том же порядке, в котором заполняем поля заявки
const ticketColumns = "id, title, description, status, created_at, updated_at"

// методы базы данных, которые нужны хранилищу
type ticketDB interface {
	Begin(context.Context) (pgx.Tx, error)
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// хранилище заявок в PostgreSQL
type TicketStorage struct {
	database ticketDB
}

// при запуске создаём таблицы заявок и очереди событий, если их ещё нет
func NewTicketStorage(ctx context.Context, database ticketDB) (TicketStorage, error) {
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

// собираем запрос на создание заявки и передаём его в saveTicketAndEvent
func (storage TicketStorage) CreateTicket(ctx context.Context, title, description string) (models.Ticket, error) {
	query, args := postgres.Insert("tickets").
		Columns("title", "description").
		Values(title, description).
		Suffix("RETURNING " + ticketColumns).MustSql()
	return storage.saveTicketAndEvent(ctx, query, args, models.TicketCreated, "")
}

// получаем все заявки по возрастанию ID
func (storage TicketStorage) ListTickets(ctx context.Context) ([]models.Ticket, error) {
	query, args := postgres.Select(ticketColumns).From("tickets").OrderBy("id").MustSql()
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Ticket])
}

// ищем заявку в PostgreSQL по ID
func (storage TicketStorage) GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error) {
	query, args := postgres.Select(ticketColumns).From("tickets").
		Where(squirrel.Eq{"id": ticketID}).MustSql()
	ticket, err := scanTicket(storage.database.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, models.ErrNotFound
	}
	return ticket, err
}

// меняем статус только если заявка сейчас на нужном этапе
func (storage TicketStorage) ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error) {
	previousStatus, canChange := models.PreviousTicketStatus(status)
	if !canChange {
		return storage.checkCurrentStatus(ctx, ticketID, status)
	}
	query, args := postgres.Update("tickets").
		Set("status", status).Set("updated_at", squirrel.Expr("clock_timestamp()")).
		Where(squirrel.Eq{"id": ticketID, "status": previousStatus}).
		Suffix("RETURNING " + ticketColumns).MustSql()
	ticket, err := storage.saveTicketAndEvent(ctx, query, args, models.TicketStatusChanged, previousStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.checkCurrentStatus(ctx, ticketID, status)
	}
	return ticket, err
}

// отличаем повторную установку того же статуса от запрещённого перехода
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

// сохраняем заявку и событие в одной транзакции
func (storage TicketStorage) saveTicketAndEvent(ctx context.Context, ticketQuery string, ticketArgs []any, eventType, oldStatus string) (models.Ticket, error) {
	transaction, err := storage.database.Begin(ctx)
	if err != nil {
		return models.Ticket{}, err
	}
	// если выйдем до Commit, отменим все изменения
	defer transaction.Rollback(ctx)

	// выполняем INSERT или UPDATE и читаем заявку, которую вернул PostgreSQL
	ticket, err := scanTicket(transaction.QueryRow(ctx, ticketQuery, ticketArgs...))
	if err != nil {
		return models.Ticket{}, err
	}

	// добавляем событие в очередь для отправки в Kafka
	eventQuery, eventArgs := postgres.Insert("ticket_outbox").
		Columns("ticket_id", "event_type", "old_status", "new_status", "created_at").
		Values(ticket.ID, eventType, oldStatus, ticket.Status, ticket.UpdatedAt).MustSql()
	if _, err := transaction.Exec(ctx, eventQuery, eventArgs...); err != nil {
		return models.Ticket{}, err
	}

	// фиксируем обе записи вместе
	return ticket, transaction.Commit(ctx)
}

// переносим данные из строки PostgreSQL в поля заявки
func scanTicket(row pgx.Row) (models.Ticket, error) {
	var ticket models.Ticket
	err := row.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &ticket.Status, &ticket.CreatedAt, &ticket.UpdatedAt)
	return ticket, err
}
