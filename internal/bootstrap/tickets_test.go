package bootstrap

import (
	"context"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	ticketapi "ticket-system/internal/api/ticket_api"
	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

func TestPostTicketReadsTitleAndDescription(test *testing.T) {
	var ticket pb.Ticket
	sendTicketRequest(test, "POST", "/tickets", `{"title":"  Cannot connect  ","description":"Laptop"}`, 200, nil, &ticket)
	if ticket.GetTitle() != "Cannot connect" || ticket.GetDescription() != "Laptop" {
		test.Fatalf("unexpected ticket: %v", &ticket)
	}
}

func TestGetTicketReadsPathID(test *testing.T) {
	var ticket pb.Ticket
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

func TestGetHistoryForwardsTicketIDOverGRPC(test *testing.T) {
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	pb.RegisterHistoryServiceServer(server, ticketapi.History{ListTicketHistory: func(_ context.Context, ticketID int64) ([]models.HistoryEntry, error) {
		return []models.HistoryEntry{{TicketID: ticketID}}, nil
	}})
	go server.Serve(listener)
	test.Cleanup(server.Stop)

	connection, err := grpc.NewClient("passthrough:///history", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(func() { _ = connection.Close() })

	var response pb.GetHistoryResponse
	sendTicketRequest(test, "GET", "/tickets/42/history", "", 200, pb.NewHistoryServiceClient(connection), &response)
	if len(response.History) != 1 || response.History[0].GetTicketId() != 42 {
		test.Fatalf("unexpected history: %v", &response)
	}
}

func sendTicketRequest(test *testing.T, method, path, body string, wantStatus int, history pb.HistoryServiceClient, responseMessage proto.Message) {
	test.Helper()
	service := ticketservice.New(gatewayTicketStore{}, emptyTicketCache{})
	router, err := ticketRouter(test.Context(), ticketapi.NewTickets(service, history, nil))
	if err != nil {
		test.Fatal(err)
	}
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

type gatewayTicketStore struct{ ticketservice.TicketStorage }

func (gatewayTicketStore) CreateTicket(_ context.Context, title, description string) (models.Ticket, error) {
	return models.Ticket{ID: 42, Title: title, Description: description}, nil
}

func (gatewayTicketStore) GetTicket(_ context.Context, ticketID int64) (models.Ticket, error) {
	if ticketID != 42 {
		return models.Ticket{}, models.ErrNotFound
	}
	return models.Ticket{ID: ticketID, Status: models.StatusNew}, nil
}

type emptyTicketCache struct{ ticketservice.TicketCache }

func (emptyTicketCache) GetCachedTicket(context.Context, int64) (models.Ticket, bool, error) {
	return models.Ticket{}, false, nil
}
