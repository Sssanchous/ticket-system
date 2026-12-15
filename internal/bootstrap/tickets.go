package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	"ticket-system/config"
	ticketapi "ticket-system/internal/api/ticket_api"
	"ticket-system/internal/pb/swagger"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/producer"
	"ticket-system/internal/services/ticketservice"
	"ticket-system/internal/storage/redisstorage"
	"ticket-system/internal/storage/ticketstorage"
)

// готовим таблицы заявок и outbox, запускаем HTTP API и продюсер Kafka
func RunTicket(ctx context.Context, settings config.TicketConfig, database *pgxpool.Pool) error {
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	ticketStorage, err := ticketstorage.NewTicketStorage(setup, database)
	cancel()
	if err != nil {
		return err
	}

	// настраиваем связь с сервисами истории и уведомлений через gRPC
	transport := grpc.WithTransportCredentials(insecure.NewCredentials())
	historyConnection, err := grpc.NewClient(settings.HistoryAddress, transport)
	if err != nil {
		return err
	}
	defer historyConnection.Close()
	notificationConnection, err := grpc.NewClient(settings.NotificationAddress, transport)
	if err != nil {
		return err
	}
	defer notificationConnection.Close()

	// передаём сервису заявок хранилище PostgreSQL и кеш Redis
	ticketCache := redisstorage.NewTicketCache(settings.RedisAddress)
	defer ticketCache.Close()
	ticketService := ticketservice.New(ticketStorage, ticketCache)

	// даём обработчику доступ к заявкам, истории и уведомлениям
	ticketHandler := ticketapi.NewTickets(
		ticketService,
		pb.NewHistoryServiceClient(historyConnection),
		pb.NewNotificationServiceClient(notificationConnection),
	)
	router, err := ticketRouter(ctx, ticketHandler)
	if err != nil {
		return err
	}

	// в фоне отправляем события из таблицы ticket_outbox в Kafka
	stopProducer := startWorker(ctx, func(ctx context.Context) {
		producer.PublishTickets(ctx, settings.KafkaBroker, ticketStorage)
	})
	defer stopProducer()

	// задаём адрес сервера и ограничения по времени для HTTP-запросов
	server := http.Server{
		Addr:              settings.ListenAddress,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	// запускаем HTTP-сервер в отдельной горутине
	serverResult := make(chan error, 1)
	go func() { serverResult <- server.ListenAndServe() }()
	slog.Info("starting ticket REST API", "address", settings.ListenAddress)

	// ждём ошибки сервера или сигнала остановки приложения
	select {
	case err := <-serverResult:
		return err
	case <-ctx.Done():
		// даём серверу до 5 секунд на завершение текущих запросов
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}

// настраиваем маршруты для Swagger и запросов к заявкам
func ticketRouter(ctx context.Context, ticketHandler pb.TicketServiceServer) (http.Handler, error) {
	// отдаём браузеру страницу Swagger и описание API
	router := chi.NewRouter()
	router.Get("/swagger.json", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write(swagger.TicketSpec)
	})
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))

	// сохраняем имена полей из proto и включаем в JSON даже пустые поля
	gateway := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
	}))

	// передаём HTTP-запросы прямо обработчику заявок внутри этого сервиса
	if err := pb.RegisterTicketServiceHandlerServer(ctx, gateway, ticketHandler); err != nil {
		return nil, err
	}
	router.Mount("/", gateway)
	return router, nil
}
