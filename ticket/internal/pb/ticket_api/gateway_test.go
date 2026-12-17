package ticket_api_test

import (
	"context"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	historypb "github.com/Sssanchous/ticket-system/ticket/internal/pb/history_api"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	notificationpb "github.com/Sssanchous/ticket-system/ticket/internal/pb/notification_api"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

// Проверяем один HTTP-контракт при прямом вызове обработчика и при передаче через gRPC.
func TestTicketGateway(t *testing.T) {
	local, remote := runtime.NewServeMux(), runtime.NewServeMux()
	if err := pb.RegisterTicketServiceHandlerServer(t.Context(), local, ticketServer{}); err != nil {
		t.Fatal(err)
	}
	if err := pb.RegisterTicketServiceHandler(t.Context(), remote, ticketConnection(t)); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		method, path, body string
		code               int
		want               proto.Message
	}{
		{"POST", "/tickets", `{"title":"Сеть","description":"Нет доступа"}`, 200,
			&pbmodels.Ticket{Id: 42, Title: "Сеть", Description: "Нет доступа", Status: "new"}},
		{"GET", "/tickets", "", 200, &pb.ListTicketsResponse{Tickets: []*pbmodels.Ticket{{Id: 42}, {Id: 43}}}},
		{"GET", "/tickets/9007199254740993", "", 200, &pbmodels.Ticket{Id: 9007199254740993}},
		{"PATCH", "/tickets/42/status", `{"status":"in_progress"}`, 200, &pbmodels.Ticket{Id: 42, Status: "in_progress"}},
		{"GET", "/tickets/42/history", "", 200,
			&historypb.GetHistoryResponse{History: []*pbmodels.HistoryEntry{{TicketId: 42, EventId: 7, NewStatus: "new"}}}},
		{"GET", "/tickets/42/notifications", "", 200,
			&notificationpb.GetNotificationsResponse{Notifications: []*pbmodels.Notification{{TicketId: 42, EventId: 7, Message: "Создана"}}}},
		// Невалидный JSON, неверный тип ID, переполнение int64 и ошибка от сервиса.
		{"POST", "/tickets", `{"title":`, 400, nil},
		{"PATCH", "/tickets/42/status", `{"status":`, 400, nil},
		{"PATCH", "/tickets/abc/status", `{"status":"closed"}`, 400, nil},
		{"GET", "/tickets/9223372036854775808", "", 400, nil},
		{"GET", "/tickets/abc/history", "", 400, nil},
		{"GET", "/tickets/abc/notifications", "", 400, nil},
		{"GET", "/tickets/99", "", 404, nil},
	}
	for name, mux := range map[string]*runtime.ServeMux{"local": local, "grpc": remote} {
		for _, tc := range cases {
			t.Run(name+"/"+tc.method+" "+tc.path, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				req := httptest.NewRequestWithContext(ctx, tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != tc.code {
					t.Fatalf("HTTP %d, want %d: %s", rec.Code, tc.code, rec.Body)
				}
				if tc.want == nil {
					return
				}
				got := tc.want.ProtoReflect().New().Interface()
				if err := protojson.Unmarshal(rec.Body.Bytes(), got); err != nil {
					t.Fatal(err)
				}
				if !proto.Equal(got, tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			})
		}
	}
}

// Соединение в памяти позволяет проверить сериализацию без Docker и открытых портов.
func ticketConnection(t *testing.T) *grpc.ClientConn {
	t.Helper()
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	pb.RegisterTicketServiceServer(server, ticketServer{})
	go server.Serve(listener)
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///tickets", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// Возвращаем поля из запроса, чтобы заметить потерю данных при разборе URL и JSON.
type ticketServer struct {
	pb.UnimplementedTicketServiceServer
}

func (ticketServer) CreateTicket(_ context.Context, req *pb.CreateTicketRequest) (*pbmodels.Ticket, error) {
	return &pbmodels.Ticket{Id: 42, Title: req.GetTitle(), Description: req.GetDescription(), Status: "new"}, nil
}

func (ticketServer) ListTickets(context.Context, *pb.ListTicketsRequest) (*pb.ListTicketsResponse, error) {
	return &pb.ListTicketsResponse{Tickets: []*pbmodels.Ticket{{Id: 42}, {Id: 43}}}, nil
}

func (ticketServer) GetTicket(_ context.Context, req *pb.TicketRequest) (*pbmodels.Ticket, error) {
	if req.GetId() == 99 {
		return nil, status.Error(codes.NotFound, "ticket not found")
	}
	return &pbmodels.Ticket{Id: req.GetId()}, nil
}

func (ticketServer) ChangeStatus(_ context.Context, req *pb.ChangeStatusRequest) (*pbmodels.Ticket, error) {
	return &pbmodels.Ticket{Id: req.GetId(), Status: req.GetChange().GetStatus()}, nil
}

func (ticketServer) GetHistory(_ context.Context, req *pb.TicketRequest) (*historypb.GetHistoryResponse, error) {
	entry := &pbmodels.HistoryEntry{TicketId: req.GetId(), EventId: 7, NewStatus: "new"}
	return &historypb.GetHistoryResponse{History: []*pbmodels.HistoryEntry{entry}}, nil
}

func (ticketServer) GetNotifications(_ context.Context, req *pb.TicketRequest) (*notificationpb.GetNotificationsResponse, error) {
	notice := &pbmodels.Notification{TicketId: req.GetId(), EventId: 7, Message: "Создана"}
	return &notificationpb.GetNotificationsResponse{Notifications: []*pbmodels.Notification{notice}}, nil
}
