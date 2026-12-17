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

	"github.com/Sssanchous/ticket-system/notification/config"
	"github.com/Sssanchous/ticket-system/notification/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/notification/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/notification/internal/pb/notification_api"
)

func TestNotificationOverGRPC(t *testing.T) {
	service := InitNotificationService(&eventStore{})
	data := []byte(`{"event_id":7,"ticket_id":42,"type":"ticket.created","new_status":"new","created_at":"2026-01-01T10:00:00Z"}`)
	processor := InitTicketEventProcessor(service)
	if err := processor.Handle(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	server := InitNotificationAPI(service)
	listener := bufconn.Listen(64 * 1024)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewNotificationServiceClient(conn)
	response, err := client.GetNotifications(t.Context(), &pbmodels.EventsRequest{TicketId: 42})
	if err != nil || len(response.Notifications) != 1 || response.Notifications[0].TicketId != 42 || response.Notifications[0].Message != "Заявка №42 создана" || response.Notifications[0].EventId != 7 {
		t.Fatalf("response=%v err=%v", response, err)
	}
	if _, err := client.GetNotifications(t.Context(), &pbmodels.EventsRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid id: %v", err)
	}
}

type eventStore struct{ notice models.Notification }

func (store *eventStore) SaveNotification(_ context.Context, notice models.Notification) error {
	store.notice = notice
	return nil
}

func (store *eventStore) ListTicketNotifications(_ context.Context, id int64) ([]models.Notification, error) {
	if id != store.notice.TicketID {
		return nil, nil
	}
	return []models.Notification{store.notice}, nil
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

func TestNotificationStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	service := InitNotificationService(&eventStore{})
	consumer := InitNotificationConsumer("127.0.0.1:9092", InitTicketEventProcessor(service))
	if err := AppRun(ctx, "127.0.0.1:0", InitNotificationAPI(service), consumer); err != nil {
		t.Fatalf("stop notification service: %v", err)
	}
}
