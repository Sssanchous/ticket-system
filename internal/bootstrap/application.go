package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticket-system/config"
	"ticket-system/internal/storage/pgstorage"
)

// подключаем базу и запускаем микросервис, выбранный через APP_SERVICE
func RunTicketApp(ctx context.Context, settings config.TicketConfig) error {
	// создаём пул подключений к PostgreSQL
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
		service, server := initHistoryService(historyStorage)
		return serveProjection(ctx, server, settings, service.HandleTicketEvent)
	case "notification":
		notificationStorage, err := pgstorage.NewNotificationStorage(setup, database)
		if err != nil {
			return err
		}
		service, server := initNotificationService(notificationStorage)
		return serveProjection(ctx, server, settings, service.HandleTicketEvent)
	case "ticket":
		ticketStorage, err := pgstorage.NewTicketStorage(setup, database)
		if err != nil {
			return err
		}
		return serveTickets(ctx, settings, ticketStorage)
	default:
		return fmt.Errorf("unknown APP_SERVICE %q", settings.Role)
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
