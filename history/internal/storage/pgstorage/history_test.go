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

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

func TestHistoryIgnoresDuplicateEventID(test *testing.T) {
	database := &testDB{}
	storage, err := NewHistoryStorage(test.Context(), database)
	if err != nil || !strings.Contains(database.writeSQL, "event_id BIGINT NOT NULL UNIQUE") {
		test.Fatalf("history must have a unique event_id: %v", err)
	}
	entry := models.HistoryEntry{EventID: 7, TicketID: 42, NewStatus: "new", CreatedAt: time.Now().UTC()}
	if err := storage.SaveHistoryEntry(test.Context(), entry); err != nil {
		test.Fatal(err)
	}
	if !strings.Contains(database.writeSQL, "ON CONFLICT (event_id) DO NOTHING") ||
		!slices.Equal(database.writeArgs, []any{entry.EventID, entry.TicketID, "", "new", entry.CreatedAt}) {
		test.Fatalf("history insert: %s %v", database.writeSQL, database.writeArgs)
	}
}

func TestListHistoryByTicketID(test *testing.T) {
	database := &testDB{}
	storage, err := NewHistoryStorage(test.Context(), database)
	if err != nil {
		test.Fatal(err)
	}
	_, err = storage.ListTicketHistory(test.Context(), 42)
	if !errors.Is(err, errQuery) || !strings.Contains(database.readSQL, "FROM history WHERE ticket_id = $1 ORDER BY event_id") ||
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

	if _, err := NewHistoryStorage(t.Context(), pool); !errors.Is(err, offline) {
		t.Fatalf("history: %v", err)
	}
}

func TestHistoryRowToHistoryEntry(t *testing.T) {
	row := historyRow{
		ID: 3, EventID: 7, TicketID: 42, OldStatus: "new",
		NewStatus: "in_progress", CreatedAt: time.Now().UTC(),
	}
	want := models.HistoryEntry{
		ID: 3, EventID: 7, TicketID: 42, OldStatus: models.StatusNew,
		NewStatus: models.StatusInProgress, CreatedAt: row.CreatedAt,
	}
	if got := row.toHistoryEntry(); got != want {
		t.Fatalf("history entry = %+v, want %+v", got, want)
	}
}
