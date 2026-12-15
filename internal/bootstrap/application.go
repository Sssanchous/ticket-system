package bootstrap

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticket-system/config"
)

const setupTimeout = 10 * time.Second

// каждая точка входа передаёт свою функцию запуска и имя сервиса
func RunCommand(role string, run func(context.Context, config.TicketConfig, *pgxpool.Pool) error) error {
	settings, err := config.LoadAndValidate(role)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// открываем пул только для базы текущего сервиса
	database, err := pgxpool.NewWithConfig(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer database.Close()

	return run(ctx, settings, database)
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
