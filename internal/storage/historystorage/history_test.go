package historystorage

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

// проверяем, что SQL защищает историю от повторов по event_id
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

// выбираем записи одной заявки в порядке событий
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
