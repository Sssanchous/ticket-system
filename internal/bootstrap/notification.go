package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"ticket-system/config"
	notificationapi "ticket-system/internal/api/notification_api"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/notificationservice"
	"ticket-system/internal/storage/notificationstorage"
)

// готовим таблицу уведомлений и передаём события Kafka сервису уведомлений
func RunNotification(ctx context.Context, settings config.TicketConfig, database *pgxpool.Pool) error {
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	storage, err := notificationstorage.NewNotificationStorage(setup, database)
	cancel()
	if err != nil {
		return err
	}
	service, server := initNotificationService(storage)
	return serveProjection(ctx, server, settings, service.HandleTicketEvent)
}

// один сервис уведомлений обрабатывает запросы gRPC и события Kafka
func initNotificationService(storage notificationservice.Storage) (notificationservice.Service, *grpc.Server) {
	service := notificationservice.New(storage)
	handler := notificationapi.NewNotifications(service)
	server := grpc.NewServer()
	pb.RegisterNotificationServiceServer(server, handler)
	return service, server
}
