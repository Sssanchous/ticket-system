package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	"ticket-system/config"
	ticketapi "ticket-system/internal/api/ticket_api"
	"ticket-system/internal/events/producer"
	"ticket-system/internal/pb/swagger"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
	"ticket-system/internal/storage/pgstorage"
	"ticket-system/internal/storage/redisstorage"
)

func serveTickets(ctx context.Context, settings config.TicketConfig, ticketStorage pgstorage.TicketStorage) error {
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

	ticketCache := redisstorage.NewTicketCache(settings.RedisAddress)
	defer ticketCache.Close()
	ticketService := ticketservice.New(ticketStorage, ticketCache)
	ticketHandler := ticketapi.NewTickets(
		ticketService,
		pb.NewHistoryServiceClient(historyConnection),
		pb.NewNotificationServiceClient(notificationConnection),
	)
	router, err := ticketRouter(ctx, ticketHandler)
	if err != nil {
		return err
	}

	stopProducer := startWorker(ctx, func(ctx context.Context) {
		producer.PublishTickets(ctx, settings.KafkaBroker, ticketStorage)
	})
	defer stopProducer()
	server := http.Server{
		Addr:              settings.ListenAddress,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	serverResult := make(chan error, 1)
	go func() { serverResult <- server.ListenAndServe() }()
	slog.Info("starting ticket REST API", "address", settings.ListenAddress)
	select {
	case err := <-serverResult:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}

func ticketRouter(ctx context.Context, ticketHandler pb.TicketServiceServer) (http.Handler, error) {
	router := chi.NewRouter()
	router.Get("/swagger.json", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write(swagger.TicketSpec)
	})
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))

	gateway := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
	}))
	if err := pb.RegisterTicketServiceHandlerServer(ctx, gateway, ticketHandler); err != nil {
		return nil, err
	}
	router.Mount("/", gateway)
	return router, nil
}
