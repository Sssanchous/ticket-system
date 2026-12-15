package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"ticket-system/config"
	historyapi "ticket-system/internal/api/history_api"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/historyservice"
	"ticket-system/internal/storage/historystorage"
)

// готовим таблицу истории и передаём события Kafka сервису истории
func RunHistory(ctx context.Context, settings config.TicketConfig, database *pgxpool.Pool) error {
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	storage, err := historystorage.NewHistoryStorage(setup, database)
	cancel()
	if err != nil {
		return err
	}
	service, server := initHistoryService(storage)
	return serveProjection(ctx, server, settings, service.HandleTicketEvent)
}

// один сервис истории обрабатывает запросы gRPC и события Kafka
func initHistoryService(storage historyservice.Storage) (historyservice.Service, *grpc.Server) {
	service := historyservice.New(storage)
	handler := historyapi.NewHistory(service)
	server := grpc.NewServer()
	pb.RegisterHistoryServiceServer(server, handler)
	return service, server
}
