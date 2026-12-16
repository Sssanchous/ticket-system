package bootstrap

import (
	"context"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	ticketapi "ticket-system/internal/api/ticket_api"
	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

// Страница Swagger должна открываться и показывать все шесть HTTP-методов из proto.
func TestSwaggerRoutes(t *testing.T) {
	router, err := ticketRouter(t.Context(), ticketapi.Tickets{})
	if err != nil {
		t.Fatal(err)
	}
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

// проверяем, что сервис убрал пробелы по краям заголовка и сохранил описание
func TestPostTicketReadsTitleAndDescription(test *testing.T) {
	var ticket pb.Ticket
	sendTicketRequest(test, "POST", "/tickets", `{"title":"  Cannot connect  ","description":"Laptop"}`, 200, nil, &ticket)
	if ticket.GetTitle() != "Cannot connect" || ticket.GetDescription() != "Laptop" {
		test.Fatalf("unexpected ticket: %v", &ticket)
	}
}

// для отладки ставим точку остановки в обработчике GetTicket
// проверяем, что обработчик получает ID заявки из адреса запроса
func TestGetTicketReadsPathID(test *testing.T) {
	var ticket pb.Ticket
	sendTicketRequest(test, "GET", "/tickets/42", "", 200, nil, &ticket)
	if ticket.GetId() != 42 {
		test.Fatalf("ticket ID = %d", ticket.GetId())
	}
}

// ожидаем код 400, если заголовок состоит из пробелов
func TestPostTicketRejectsEmptyTitle(test *testing.T) {
	sendTicketRequest(test, "POST", "/tickets", `{"title":" "}`, 400, nil, nil)
}

// ожидаем код 400, если в запросе незаконченный JSON
func TestPostTicketRejectsMalformedJSON(test *testing.T) {
	sendTicketRequest(test, "POST", "/tickets", `{"title":`, 400, nil, nil)
}

// ожидаем код 404 для несуществующей заявки
func TestMissingTicketReturns404(test *testing.T) {
	sendTicketRequest(test, "GET", "/tickets/99", "", 404, nil, nil)
}

// проверяем список заявок через HTTP-шлюз
func TestListTicketsReturnsTickets(test *testing.T) {
	var response pb.ListTicketsResponse
	sendTicketRequest(test, "GET", "/tickets", "", 200, nil, &response)
	if len(response.Tickets) != 1 || response.Tickets[0].Id != 42 {
		test.Fatalf("unexpected list: %v", &response)
	}
}

// проверяем ID из пути, статус из тела запроса и HTTP-коды ошибок
func TestPatchTicketStatus(test *testing.T) {
	var response pb.Ticket
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"in_progress"}`, 200, nil, &response)
	if response.Id != 42 || response.Status != models.StatusInProgress {
		test.Fatalf("unexpected update: %v", &response)
	}
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"CLOSED"}`, 400, nil, nil)
	sendTicketRequest(test, "PATCH", "/tickets/42/status", `{"status":"closed"}`, 409, nil, nil)
}

// передаём одно событие обоим сервисам и читаем результаты через HTTP и gRPC
func TestGetHistoryAndNotificationsOverGRPC(test *testing.T) {
	history, historyServer := initHistoryService(&projectionStore{})
	notifications, notificationServer := initNotificationService(&projectionStore{})
	event := models.TicketEvent{
		ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: models.StatusNew, CreatedAt: time.Now(),
	}
	if err := history.HandleTicketEvent(test.Context(), event); err != nil {
		test.Fatal(err)
	}
	if err := notifications.HandleTicketEvent(test.Context(), event); err != nil {
		test.Fatal(err)
	}

	clients := &projectionClients{
		history:       pb.NewHistoryServiceClient(connectTestServer(test, historyServer)),
		notifications: pb.NewNotificationServiceClient(connectTestServer(test, notificationServer)),
	}
	var records pb.GetHistoryResponse
	sendTicketRequest(test, "GET", "/tickets/42/history", "", 200, clients, &records)
	if len(records.History) != 1 || records.History[0].TicketId != 42 ||
		records.History[0].EventId != 7 || records.History[0].NewStatus != "new" {
		test.Fatalf("unexpected history: %v", &records)
	}
	var notices pb.GetNotificationsResponse
	sendTicketRequest(test, "GET", "/tickets/42/notifications", "", 200, clients, &notices)
	if len(notices.Notifications) != 1 || notices.Notifications[0].TicketId != 42 ||
		notices.Notifications[0].EventId != 7 || notices.Notifications[0].Message != "Заявка №42 создана" {
		test.Fatalf("unexpected notifications: %v", &notices)
	}

	// при прямом вызове gRPC каждый сервис сам проверяет ID
	if _, err := clients.history.GetHistory(test.Context(), &pb.EventsRequest{}); status.Code(err) != codes.InvalidArgument {
		test.Fatalf("history with missing ID: %v", err)
	}
	if _, err := clients.notifications.GetNotifications(test.Context(), &pb.EventsRequest{}); status.Code(err) != codes.InvalidArgument {
		test.Fatalf("notifications with missing ID: %v", err)
	}
}

type projectionClients struct {
	history       pb.HistoryServiceClient
	notifications pb.NotificationServiceClient
}

func connectTestServer(test *testing.T, server *grpc.Server) *grpc.ClientConn {
	test.Helper()
	// запускаем тестовый сервер в памяти без открытия сетевого порта
	listener := bufconn.Listen(64 * 1024)
	go server.Serve(listener)
	test.Cleanup(server.Stop)

	// подключаем клиент к серверу в памяти
	connection, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(func() { _ = connection.Close() })

	return connection
}

// собираем обработчик с тестовым хранилищем и пустым кешем
func sendTicketRequest(test *testing.T, method, path, body string, wantStatus int, clients *projectionClients, responseMessage proto.Message) {
	test.Helper()
	if clients == nil {
		clients = &projectionClients{}
	}
	service := ticketservice.New(gatewayTicketStore{}, emptyTicketCache{})
	router, err := ticketRouter(test.Context(), ticketapi.NewTickets(service, clients.history, clients.notifications))
	if err != nil {
		test.Fatal(err)
	}
	// отправляем запрос через маршрутизатор и проверяем код ответа
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != wantStatus {
		test.Fatalf("%s %s returned %d: %s", method, path, response.Code, response.Body)
	}
	// разбираем тело ответа только для тестов, которым нужны данные
	if responseMessage == nil {
		return
	}
	if err := protojson.Unmarshal(response.Body.Bytes(), responseMessage); err != nil {
		test.Fatal(err)
	}
}

// отдельный экземпляр для каждой тестовой базы
type projectionStore struct {
	entry  models.HistoryEntry
	notice models.Notification
}

func (store *projectionStore) SaveHistoryEntry(_ context.Context, entry models.HistoryEntry) error {
	store.entry = entry
	return nil
}

func (store *projectionStore) ListTicketHistory(_ context.Context, id int64) ([]models.HistoryEntry, error) {
	if id != store.entry.TicketID {
		return nil, nil
	}
	return []models.HistoryEntry{store.entry}, nil
}

func (store *projectionStore) SaveNotification(_ context.Context, notice models.Notification) error {
	store.notice = notice
	return nil
}

func (store *projectionStore) ListTicketNotifications(_ context.Context, id int64) ([]models.Notification, error) {
	if id != store.notice.TicketID {
		return nil, nil
	}
	return []models.Notification{store.notice}, nil
}

// подменяем базу хранилищем, в котором есть только заявка №42
type gatewayTicketStore struct{}

func (gatewayTicketStore) ListTickets(context.Context) ([]models.Ticket, error) {
	return []models.Ticket{{ID: 42, Status: models.StatusNew}}, nil
}

func (gatewayTicketStore) ChangeTicketStatus(_ context.Context, id int64, status string) (models.Ticket, error) {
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

// имитируем пустой кеш, чтобы сервис читал заявку из хранилища
type emptyTicketCache struct{ ticketservice.TicketCache }

func (emptyTicketCache) GetCachedTicket(context.Context, int64) (models.Ticket, bool, error) {
	return models.Ticket{}, false, nil
}
