package pgstorage

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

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

func TestStorageSetupStopsOnDatabaseFailure(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://admin@postgres:5432/test")
	if err != nil {
		t.Fatal(err)
	}
	offline := errors.New("database offline")
	cfg.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return offline }
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := NewNotificationStorage(t.Context(), pool); !errors.Is(err, offline) {
		t.Fatalf("notification: %v", err)
	}
}

func TestNotificationRowToNotification(t *testing.T) {
	row := notificationRow{
		ID: 3, EventID: 7, TicketID: 42, Message: "Заявка №42 создана", CreatedAt: time.Now().UTC(),
	}
	want := models.Notification{
		ID: 3, EventID: 7, TicketID: 42, Message: row.Message, CreatedAt: row.CreatedAt,
	}
	if got := row.toNotification(); got != want {
		t.Fatalf("notification = %+v, want %+v", got, want)
	}
}
