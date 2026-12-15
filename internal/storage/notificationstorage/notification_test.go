package notificationstorage

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ticket-system/internal/models"
)

// проверяем текст уведомления и защиту от повторов по event_id
func TestNotificationsIgnoreDuplicateEventID(test *testing.T) {
	database := &testDB{}
	storage, err := NewNotificationStorage(test.Context(), database)
	if err != nil || !strings.Contains(database.writeSQL, "event_id BIGINT NOT NULL UNIQUE") {
		test.Fatalf("notifications must have a unique event_id: %v", err)
	}
	notice := models.Notification{EventID: 7, TicketID: 42, Message: "Заявка №42 создана", CreatedAt: time.Now().UTC()}
	if err := storage.SaveNotification(test.Context(), notice); err != nil {
		test.Fatal(err)
	}
	if !strings.Contains(database.writeSQL, "ON CONFLICT (event_id) DO NOTHING") ||
		!slices.Equal(database.writeArgs, []any{notice.EventID, notice.TicketID, notice.Message, notice.CreatedAt}) {
		test.Fatalf("notification insert: %s %v", database.writeSQL, database.writeArgs)
	}
}

// выбираем записи одной заявки в порядке событий
func TestListNotificationByTicketID(test *testing.T) {
	database := &testDB{}
	storage, err := NewNotificationStorage(test.Context(), database)
	if err != nil {
		test.Fatal(err)
	}
	_, err = storage.ListTicketNotifications(test.Context(), 42)
	if !errors.Is(err, errQuery) || !strings.Contains(database.readSQL, "FROM notifications WHERE ticket_id = $1 ORDER BY event_id") ||
		!slices.Equal(database.readArgs, []any{int64(42)}) {
		test.Fatalf("unexpected query: %s %v, error %v", database.readSQL, database.readArgs, err)
	}
}

var errQuery = errors.New("query failed")

type testDB struct {
	writeSQL, readSQL   string
	writeArgs, readArgs []any
}

func (database *testDB) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	database.writeSQL, database.writeArgs = query, args
	return pgconn.CommandTag{}, nil
}

func (database *testDB) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	database.readSQL, database.readArgs = query, args
	return nil, errQuery
}
