package bootstrap

import (
	"context"
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/Sssanchous/ticket-system/history/config"
	"github.com/Sssanchous/ticket-system/history/internal/models"
	pb "github.com/Sssanchous/ticket-system/history/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/history/internal/pb/models"
)

func TestHistoryOverGRPC(t *testing.T) {
	service := InitHistoryService(&eventStore{})
	data := []byte(`{"event_id":7,"ticket_id":42,"type":"ticket.created","new_status":"new","created_at":"2026-01-01T10:00:00Z"}`)
	processor := InitTicketEventProcessor(service)
	if err := processor.Handle(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	server := InitHistoryAPI(service)
	listener := bufconn.Listen(64 * 1024)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewHistoryServiceClient(conn)
	response, err := client.GetHistory(t.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if err != nil || len(response.History) != 1 || response.History[0].TicketId != 42 || response.History[0].NewStatus != "new" || response.History[0].EventId != 7 {
		t.Fatalf("response=%v err=%v", response, err)
	}
	if _, err := client.GetHistory(t.Context(), &pbmodels.EventsRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid id: %v", err)
	}
}

type eventStore struct {
	entry models.HistoryEntry
}

func (store *eventStore) SaveHistoryEntry(_ context.Context, entry models.HistoryEntry) error {
	store.entry = entry
	return nil
}

func (store *eventStore) ListTicketHistory(_ context.Context, id int64) ([]models.HistoryEntry, error) {
	if id != store.entry.TicketID {
		return nil, nil
	}
	return []models.HistoryEntry{store.entry}, nil
}

func TestInvalidListenAddressStopsBeforeKafka(t *testing.T) {
	server := grpc.NewServer()
	t.Cleanup(server.Stop)
	var addressError *net.AddrError
	if err := AppRun(t.Context(), "localhost", server, nil); !errors.As(err, &addressError) {
		t.Fatalf("expected a listen address error, got %v", err)
	}
}

func TestStopWorkerWaitsForCleanup(t *testing.T) {
	finished := make(chan struct{})
	stop := startWorker(t.Context(), func(ctx context.Context) {
		<-ctx.Done()
		close(finished)
	})
	stop()
	select {
	case <-finished:
	default:
		t.Fatal("stop returned before worker cleanup")
	}
	if t.Context().Err() != nil {
		t.Fatal("worker canceled parent context")
	}
}

func TestInvalidDatabaseURL(t *testing.T) {
	for _, address := range []string{"", "mysql://db/test", "postgres://db/test?pool_max_conns=oops"} {
		if _, closeDB, err := InitPGStorage(t.Context(), config.Config{DatabaseURL: address}); err == nil {
			closeDB()
			t.Errorf("accepted invalid database URL %q", address)
		}
	}
}

func TestHistoryStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	service := InitHistoryService(&eventStore{})
	consumer := InitHistoryConsumer("127.0.0.1:9092", InitTicketEventProcessor(service))
	if err := AppRun(ctx, "127.0.0.1:0", InitHistoryAPI(service), consumer); err != nil {
		t.Fatalf("stop history service: %v", err)
	}
}
