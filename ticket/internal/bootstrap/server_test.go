package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Sssanchous/ticket-system/ticket/config"
	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	historypb "github.com/Sssanchous/ticket-system/ticket/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	notificationpb "github.com/Sssanchous/ticket-system/ticket/internal/pb/notification_api"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func TestSwaggerRoutes(t *testing.T) {
	router := testRouter(t, nil)
	page := httptest.NewRecorder()
	router.ServeHTTP(page, httptest.NewRequest("GET", "/docs/index.html", nil))
	if page.Code != 200 || !strings.Contains(page.Body.String(), "/swagger.json") {
		t.Fatalf("Swagger UI missing its specification, HTTP %d", page.Code)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/swagger.json", nil))
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &spec); err != nil || response.Code != 200 {
		t.Fatalf("Swagger JSON: HTTP %d, error %v", response.Code, err)
	}
	for path, methods := range map[string][]string{
		"/tickets":                    {"get", "post"},
		"/tickets/{id}":               {"get"},
		"/tickets/{id}/status":        {"patch"},
		"/tickets/{id}/history":       {"get"},
		"/tickets/{id}/notifications": {"get"},
	} {
		for _, method := range methods {
			if spec.Paths[path][method] == nil {
				t.Errorf("missing Swagger route %s %s", method, path)
			}
		}
	}
}

func TestPostTicketReadsTitleAndDescription(test *testing.T) {
	var ticket pbmodels.Ticket
	sendTicketRequest(test, "POST", "/tickets", `{"title":"  Cannot connect  ","description":"Laptop"}`, 200, nil, &ticket)
	if ticket.GetTitle() != "Cannot connect" || ticket.GetDescription() != "Laptop" {
		test.Fatalf("unexpected ticket: %v", &ticket)
	}
}

func TestGetTicketReadsPathID(test *testing.T) {
	var ticket pbmodels.Ticket
	sendTicketRequest(test, "GET", "/tickets/42", "", 200, nil, &ticket)
	if ticket.GetId() != 42 {
		test.Fatalf("ticket ID = %d", ticket.GetId())
	}
}

func TestPostTicketRejectsEmptyTitle(test *testing.T) {
	sendTicketRequest(test, "POST", "/tickets", `{"title":" "}`, 400, nil, nil)
}

func TestPostTicketRejectsMalformedJSON(test *testing.T) {
	sendTicketRequest(test, "POST", "/tickets", `{"title":`, 400, nil, nil)
}

func TestMissingTicketReturns404(test *testing.T) {
	sendTicketRequest(test, "GET", "/tickets/99", "", 404, nil, nil)
}

func TestMissingTicketSkipsRemoteCalls(t *testing.T) {
	sendTicketRequest(t, "GET", "/tickets/99/history", "", 404, nil, nil)
	sendTicketRequest(t, "GET", "/tickets/99/notifications", "", 404, nil, nil)
}

func TestListTicketsReturnsTickets(test *testing.T) {
	var response pb.ListTicketsResponse
	sendTicketRequest(test, "GET", "/tickets", "", 200, nil, &response)
	if len(response.Tickets) != 1 || response.Tickets[0].Id != 42 {
		test.Fatalf("unexpected list: %v", &response)
	}
}

func TestPatchTicketStatus(test *testing.T) {
	var response pbmodels.Ticket
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"in_progress"}`, 200, nil, &response)
	if response.Id != 42 || response.Status != models.StatusInProgress {
		test.Fatalf("unexpected update: %v", &response)
	}
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"CLOSED"}`, 400, nil, nil)
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"closed"}`, 409, nil, nil)
}

func TestGetHistoryAndNotificationsOverGRPC(test *testing.T) {
	remote := grpc.NewServer()
	historypb.RegisterHistoryServiceServer(remote, historyStub{})
	notificationpb.RegisterNotificationServiceServer(remote, notificationStub{})
	conn := connectTestServer(test, remote)
	clients := &serviceConnections{history: conn, notifications: conn}
	var records historypb.GetHistoryResponse
	sendTicketRequest(test, "GET", "/tickets/42/history", "", 200, clients, &records)
	if len(records.History) != 1 || records.History[0].TicketId != 42 ||
		records.History[0].Id != 3 || records.History[0].EventId != 7 ||
		records.History[0].OldStatus != "new" || records.History[0].NewStatus != "in_progress" ||
		!proto.Equal(records.History[0].CreatedAt, &timestamppb.Timestamp{Seconds: 1700000000, Nanos: 123000}) {
		test.Fatalf("unexpected history: %v", &records)
	}
	var notices notificationpb.GetNotificationsResponse
	sendTicketRequest(test, "GET", "/tickets/42/notifications", "", 200, clients, &notices)
	if len(notices.Notifications) != 1 || notices.Notifications[0].TicketId != 42 ||
		notices.Notifications[0].Id != 4 || notices.Notifications[0].EventId != 8 ||
		notices.Notifications[0].Message != "Заявка №42 создана" ||
		!proto.Equal(notices.Notifications[0].CreatedAt, &timestamppb.Timestamp{Seconds: 1700000001, Nanos: 321000}) {
		test.Fatalf("unexpected notifications: %v", &notices)
	}
}

type historyStub struct {
	historypb.UnimplementedHistoryServiceServer
}

func (historyStub) GetHistory(_ context.Context, req *pbmodels.EventsRequest) (*historypb.GetHistoryResponse, error) {
	entry := &pbmodels.HistoryEntry{
		Id: 3, TicketId: req.TicketId, EventId: 7, OldStatus: "new", NewStatus: "in_progress",
		CreatedAt: &timestamppb.Timestamp{Seconds: 1700000000, Nanos: 123000},
	}
	return &historypb.GetHistoryResponse{History: []*pbmodels.HistoryEntry{entry}}, nil
}

type notificationStub struct {
	notificationpb.UnimplementedNotificationServiceServer
}

func (notificationStub) GetNotifications(_ context.Context, req *pbmodels.EventsRequest) (*notificationpb.GetNotificationsResponse, error) {
	notice := &pbmodels.Notification{
		Id: 4, TicketId: req.TicketId, EventId: 8, Message: "Заявка №42 создана",
		CreatedAt: &timestamppb.Timestamp{Seconds: 1700000001, Nanos: 321000},
	}
	return &notificationpb.GetNotificationsResponse{Notifications: []*pbmodels.Notification{notice}}, nil
}

func TestInvalidTicketAddressStopsBeforeKafka(t *testing.T) {
	server := grpc.NewServer()
	t.Cleanup(server.Stop)
	var addressError *net.AddrError
	settings := config.Config{TicketGRPCAddress: "localhost"}
	if err := AppRun(t.Context(), settings, server, nil); !errors.As(err, &addressError) {
		t.Fatalf("expected a ticket listen address error, got %v", err)
	}
}

type serviceConnections struct {
	history       *grpc.ClientConn
	notifications *grpc.ClientConn
}

func serveInMemory(t *testing.T, server *grpc.Server) grpc.DialOption {
	t.Helper()
	listener := bufconn.Listen(64 * 1024)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	return grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return listener.DialContext(ctx)
	})
}

func connectTestServer(t *testing.T, server *grpc.Server) *grpc.ClientConn {
	t.Helper()
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), serveInMemory(t, server))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func testRouter(t *testing.T, clients *serviceConnections) http.Handler {
	t.Helper()
	if clients == nil {
		clients = &serviceConnections{}
	}
	service := InitTicketService(gatewayTicketStore{}, nil, clients.history, clients.notifications)
	server := InitTicketsAPI(service)
	router, err := ticketRouter(t.Context(), "passthrough:///tickets", serveInMemory(t, server))
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func sendTicketRequest(test *testing.T, method, path, body string, wantStatus int, clients *serviceConnections, responseMessage proto.Message) {
	test.Helper()
	router := testRouter(test, clients)
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != wantStatus {
		test.Fatalf("%s %s returned %d: %s", method, path, response.Code, response.Body)
	}

	if responseMessage == nil {
		return
	}
	if err := protojson.Unmarshal(response.Body.Bytes(), responseMessage); err != nil {
		test.Fatal(err)
	}
}

type gatewayTicketStore struct{}

func (gatewayTicketStore) ListTickets(context.Context) ([]models.Ticket, error) {
	return []models.Ticket{{ID: 42, Status: models.StatusNew}}, nil
}

func (gatewayTicketStore) ChangeTicketStatus(_ context.Context, id int64, _ string, status string) (models.Ticket, error) {
	if status == models.StatusClosed {
		return models.Ticket{}, models.ErrTransition
	}
	return models.Ticket{ID: id, Status: status}, nil
}

func (gatewayTicketStore) CreateTicket(_ context.Context, title, description string) (models.Ticket, error) {
	return models.Ticket{ID: 42, Title: title, Description: description}, nil
}

func (gatewayTicketStore) GetTicket(_ context.Context, ticketID int64) (models.Ticket, error) {
	if ticketID != 42 {
		return models.Ticket{}, models.ErrNotFound
	}
	return models.Ticket{ID: ticketID, Status: models.StatusNew}, nil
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

func TestRemoteServiceErrorsReachGateway(t *testing.T) {
	remote := grpc.NewServer(grpc.UnaryInterceptor(func(_ context.Context, _ any, _ *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
		return nil, status.Error(codes.Unavailable, "service unavailable")
	}))
	historypb.RegisterHistoryServiceServer(remote, historyStub{})
	notificationpb.RegisterNotificationServiceServer(remote, notificationStub{})
	conn := connectTestServer(t, remote)
	clients := &serviceConnections{history: conn, notifications: conn}
	sendTicketRequest(t, "GET", "/tickets/42/history", "", 503, clients, nil)
	sendTicketRequest(t, "GET", "/tickets/42/notifications", "", 503, clients, nil)
}

func TestInvalidDatabaseURL(t *testing.T) {
	for _, address := range []string{"", "mysql://db/test", "postgres://db/test?pool_max_conns=oops"} {
		if _, closeDB, err := InitPGStorage(t.Context(), config.Config{DatabaseURL: address}); err == nil {
			closeDB()
			t.Errorf("accepted invalid database URL %q", address)
		}
	}
}

func TestPostTicketRejectsNullCharacter(t *testing.T) {
	sendTicketRequest(t, "POST", "/tickets", `{"title":"a\u0000b"}`, 400, nil, nil)
	sendTicketRequest(t, "POST", "/tickets", `{"title":"a","description":"b\u0000c"}`, 400, nil, nil)
}

func TestTicketServersStopOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cfg := config.Config{ListenAddress: "127.0.0.1:0", TicketGRPCAddress: "127.0.0.1:0"}
	publisher := InitTicketProducer("127.0.0.1:9092", nil)
	if err := AppRun(ctx, cfg, grpc.NewServer(), publisher); err != nil {
		t.Fatalf("stop ticket servers: %v", err)
	}
}
