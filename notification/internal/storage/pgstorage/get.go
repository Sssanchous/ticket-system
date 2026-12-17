package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

func (storage NotificationStorage) ListTicketNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	query, args, err := postgres.Select(notificationColumns).
		From(notificationTable).Where(squirrel.Eq{"ticket_id": ticketID}).OrderBy("event_id").ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list ticket notifications query: %w", err)
	}
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Notification, error) {
		record, err := pgx.RowToStructByName[notificationRow](row)
		if err != nil {
			return models.Notification{}, err
		}
		return record.toNotification(), nil
	})
}
