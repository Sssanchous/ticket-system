package pgstorage

import (
	"context"
	"fmt"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

// сохраняем только одно уведомление на каждый event_id
func (storage NotificationStorage) SaveNotification(ctx context.Context, notification models.Notification) error {
	query, args, err := postgres.Insert(notificationTable).
		Columns("event_id", "ticket_id", "message", "created_at").
		Values(notification.EventID, notification.TicketID, notification.Message, notification.CreatedAt).
		Suffix("ON CONFLICT (event_id) DO NOTHING").ToSql()
	if err != nil {
		return fmt.Errorf("build save notification query: %w", err)
	}
	_, err = storage.database.Exec(ctx, query, args...)
	return err
}
