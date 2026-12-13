package bootstrap

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"ticket-system/config"
	ticketapi "ticket-system/internal/api/ticket_api"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/storage/pgstorage"
)

func RunTicketApp(ctx context.Context, settings config.TicketConfig) error {
	database, err := pgxpool.NewWithConfig(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer database.Close()

	setup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	switch settings.Role {
	case "history":
		historyStorage, err := pgstorage.NewHistoryStorage(setup, database)
		if err != nil {
			return err
		}
		server := grpc.NewServer()
		pb.RegisterHistoryServiceServer(server, ticketapi.History{ListTicketHistory: historyStorage.ListTicketHistory})
		return serveProjection(ctx, server, settings, historyStorage.SaveHistoryEvent)
	case "notification":
		notificationStorage, err := pgstorage.NewNotificationStorage(setup, database)
		if err != nil {
			return err
		}
		server := grpc.NewServer()
		pb.RegisterNotificationServiceServer(server, ticketapi.Notifications{ListTicketNotifications: notificationStorage.ListTicketNotifications})
		return serveProjection(ctx, server, settings, notificationStorage.SaveNotification)
	default: // Конфигурация уже проверена в main. Оставшаяся роль — ticket.
		ticketStorage, err := pgstorage.NewTicketStorage(setup, database)
		if err != nil {
			return err
		}
		return serveTickets(ctx, settings, ticketStorage)
	}
}

// Остановка фоновой задачи должна завершиться до закрытия соединения с базой.
func startWorker(ctx context.Context, work func(context.Context)) func() {
	workerContext, cancel := context.WithCancel(ctx)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		work(workerContext)
	}()
	return func() {
		cancel()
		<-finished
	}
}
