package pgstorage

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

var ticketUpdatedAt = time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)

func TestChangeMissingTicketRollsBack(t *testing.T) {
	database := &testDB{}
	storage := TicketStorage{database: database}
	_, err := storage.ChangeTicketStatus(t.Context(), 99, models.StatusNew, models.StatusInProgress)
	if !errors.Is(err, models.ErrNotFound) || !database.transaction.rolledBack ||
		database.transaction.committed || database.transaction.writeSQL != "" {
		t.Fatalf("missing ticket: error=%v, transaction=%+v", err, database.transaction)
	}
}

func TestNewStatusCannotReopenClosedTicket(t *testing.T) {
	database := &testDB{}
	storage := TicketStorage{database: database}
	database.status = "new"
	ticket, err := storage.ChangeTicketStatus(t.Context(), 42, "", models.StatusNew)
	if err != nil || ticket.Status != models.StatusNew {
		t.Fatalf("same status: ticket=%v error=%v", ticket, err)
	}
	database.status = "closed"
	_, err = storage.ChangeTicketStatus(t.Context(), 42, "", models.StatusNew)
	if !errors.Is(err, models.ErrTransition) || database.transaction.readSQL != "" {
		t.Fatalf("reopening ticket: error=%v update=%s", err, database.transaction.readSQL)
	}
}

func TestCreateTicketCommitsTicketAndEventTogether(test *testing.T) {
	database := &testDB{}
	database.transaction.status = "new"
	storage := TicketStorage{database: database}
	if _, err := storage.CreateTicket(test.Context(), "Wi-Fi", "No access"); err != nil {
		test.Fatal(err)
	}
	transaction := database.transaction
	if !transaction.committed || !strings.HasPrefix(transaction.readSQL, "INSERT INTO tickets ") ||
		!strings.HasPrefix(transaction.writeSQL, "INSERT INTO ticket_outbox ") ||
		!slices.Equal(transaction.writeArgs, []any{int64(42), models.TicketCreated, "", "new", ticketUpdatedAt}) {
		test.Fatal("ticket and creation event must be committed together")
	}
}

func TestCreateTicketRollsBackWhenEventFails(test *testing.T) {
	database := &testDB{}
	database.transaction.status = "new"
	database.transaction.writeErr = errors.New("outbox unavailable")
	storage := TicketStorage{database: database}
	_, err := storage.CreateTicket(test.Context(), "Wi-Fi", "No access")
	if !errors.Is(err, database.transaction.writeErr) || database.transaction.committed || !database.transaction.rolledBack {
		test.Fatalf("expected a rollback after the outbox error, got %v", err)
	}
}

func TestChangeTicketStatusChecksPreviousStatus(test *testing.T) {
	database := &testDB{}
	database.transaction.status = "in_progress"
	storage := TicketStorage{database: database}
	if _, err := storage.ChangeTicketStatus(test.Context(), 42, "new", "in_progress"); err != nil {
		test.Fatal(err)
	}
	transaction := database.transaction
	if !strings.Contains(transaction.readSQL, "id = $2 AND status = $3") ||
		!slices.Equal(transaction.readArgs, []any{"in_progress", int64(42), "new"}) {
		test.Fatalf("unexpected UPDATE: %s %v", transaction.readSQL, transaction.readArgs)
	}
	if !transaction.committed || !slices.Equal(transaction.writeArgs, []any{int64(42), models.TicketStatusChanged, "new", "in_progress", ticketUpdatedAt}) {
		test.Fatalf("unexpected status event: %v", transaction.writeArgs)
	}
}

func TestRepeatStatusKeepsOriginalEvent(test *testing.T) {
	database := &testDB{}
	database.status = "in_progress"
	storage := TicketStorage{database: database}
	ticket, err := storage.ChangeTicketStatus(test.Context(), 42, "new", "in_progress")
	if err != nil || ticket.Status != "in_progress" || database.transaction.writeSQL != "" {
		test.Fatalf("repeated status returned %+v, %v", ticket, err)
	}
}

func TestChangeTicketStatusRejectsSkippedStage(test *testing.T) {
	database := &testDB{}
	database.status = "new"
	storage := TicketStorage{database: database}
	_, err := storage.ChangeTicketStatus(test.Context(), 42, "in_progress", "closed")
	if !errors.Is(err, models.ErrTransition) || database.transaction.writeSQL != "" {
		test.Fatalf("skipped stage returned %v", err)
	}
}

func TestGetTicketReadsRequestedID(test *testing.T) {
	database := &testDB{}
	database.status = "new"
	storage := TicketStorage{database: database}
	ticket, err := storage.GetTicket(test.Context(), 42)
	if err != nil || ticket.ID != 42 || !strings.Contains(database.readSQL, "WHERE id = $1") ||
		!slices.Equal(database.readArgs, []any{int64(42)}) {
		test.Fatalf("GET ticket 42: %s %v, error %v", database.readSQL, database.readArgs, err)
	}
}

func TestNextTicketEventReadsOldestPendingEvent(test *testing.T) {
	database := &testDB{}
	storage := TicketStorage{database: database}
	_, found, err := storage.NextTicketEvent(test.Context())
	if err != nil || found || !strings.HasPrefix(database.readSQL, "SELECT ") ||
		!strings.Contains(database.readSQL, "FROM ticket_outbox ORDER BY event_id LIMIT 1") {
		test.Fatalf("empty outbox: %s, found %t, error %v", database.readSQL, found, err)
	}
}

func TestDeleteTicketEventRemovesOnlyConfirmedID(test *testing.T) {
	database := &testDB{}
	storage := TicketStorage{database: database}
	if err := storage.DeleteTicketEvent(test.Context(), 7); err != nil {
		test.Fatal(err)
	}
	if database.writeSQL != "DELETE FROM ticket_outbox WHERE event_id = $1" || !slices.Equal(database.writeArgs, []any{int64(7)}) {
		test.Fatalf("unexpected delete: %s %v", database.writeSQL, database.writeArgs)
	}
}

// отдельно записываем запросы к пулу и запросы внутри транзакции
type testDB struct {
	queryRecorder
	transaction queryRecorder
}

func (database *testDB) Begin(context.Context) (pgx.Tx, error) {
	return &database.transaction, nil
}

type queryRecorder struct {
	pgx.Tx
	status     ticketStatusRow
	readSQL    string
	readArgs   []any
	writeSQL   string
	writeArgs  []any
	writeErr   error
	committed  bool
	rolledBack bool
}

func (recorder *queryRecorder) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	recorder.readSQL, recorder.readArgs = query, args
	return recorder.status
}

func (recorder *queryRecorder) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	recorder.writeSQL, recorder.writeArgs = query, args
	return pgconn.CommandTag{}, recorder.writeErr
}

func (recorder *queryRecorder) Commit(context.Context) error {
	recorder.committed = true
	return nil
}

func (recorder *queryRecorder) Rollback(context.Context) error {
	recorder.rolledBack = true
	return nil
}

type ticketStatusRow string

func (status ticketStatusRow) Scan(columns ...any) error {
	if status == "" {
		return pgx.ErrNoRows
	}
	*columns[0].(*int64) = 42
	*columns[3].(*string) = string(status)
	*columns[5].(*time.Time) = ticketUpdatedAt
	return nil
}

type failingPlaceholders struct {
	table string
	err   error
}

func (format failingPlaceholders) ReplacePlaceholders(query string) (string, error) {
	if strings.Contains(query, "INSERT INTO "+format.table+" ") {
		return "", format.err
	}
	return squirrel.Dollar.ReplacePlaceholders(query)
}

func TestCreateTicketReturnsQueryBuildErrors(t *testing.T) {
	failure := errors.New("invalid placeholders")
	for _, table := range []string{"tickets", "ticket_outbox"} {
		t.Run(table, func(t *testing.T) {
			original := postgres
			t.Cleanup(func() { postgres = original })
			postgres = original.PlaceholderFormat(failingPlaceholders{table: table, err: failure})

			database := &testDB{}
			database.transaction.status = "new"
			storage := TicketStorage{database: database}
			_, err := storage.CreateTicket(t.Context(), "test", "")
			if !errors.Is(err, failure) {
				t.Fatalf("expected query build error, got %v", err)
			}
			tx := database.transaction
			if tx.committed || tx.writeSQL != "" || tx.rolledBack != (table == "ticket_outbox") {
				t.Fatalf("unexpected transaction after query build error: %+v", tx)
			}
		})
	}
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

	if _, err := NewTicketStorage(t.Context(), pool); !errors.Is(err, offline) {
		t.Fatalf("ticket: %v", err)
	}
}

func TestOutboxRowToTicketEvent(t *testing.T) {
	row := outboxRow{
		EventID: 7, TicketID: 42, EventType: "ticket.status_changed",
		OldStatus: "new", NewStatus: "in_progress", CreatedAt: ticketUpdatedAt,
	}
	want := models.TicketEvent{
		ID: 7, TicketID: 42, Type: models.TicketStatusChanged,
		OldStatus: models.StatusNew, NewStatus: models.StatusInProgress, CreatedAt: ticketUpdatedAt,
	}
	if got := row.toTicketEvent(); got != want {
		t.Fatalf("outbox event = %+v, want %+v", got, want)
	}
}
