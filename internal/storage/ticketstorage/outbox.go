package ticketstorage

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"ticket-system/internal/models"
)

// выбираем из очереди событие с наименьшим event_id
func (storage TicketStorage) NextTicketEvent(ctx context.Context) (models.TicketEvent, bool, error) {
	query, args := postgres.Select("event_id", "ticket_id", "event_type", "old_status", "new_status", "created_at").
		From("ticket_outbox").OrderBy("event_id").Limit(1).MustSql()

	// выполняем запрос и записываем результат в поля события
	var event models.TicketEvent
	err := storage.database.QueryRow(ctx, query, args...).Scan(
		&event.ID, &event.TicketID, &event.Type, &event.OldStatus, &event.NewStatus, &event.CreatedAt)

	// если очередь пуста, возвращаем false без ошибки
	if errors.Is(err, pgx.ErrNoRows) {
		return models.TicketEvent{}, false, nil
	}
	return event, err == nil, err
}

// после подтверждения Kafka удаляем из очереди только отправленное событие
func (storage TicketStorage) DeleteTicketEvent(ctx context.Context, eventID int64) error {
	query, args := postgres.Delete("ticket_outbox").Where(squirrel.Eq{"event_id": eventID}).MustSql()
	_, err := storage.database.Exec(ctx, query, args...)
	return err
}
