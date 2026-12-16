package bootstrap

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"ticket-system/config"
)

// Проверяем выбор базы и передачу ошибки запуска без подключения к реальному PostgreSQL.
func TestRunCommandUsesConfiguredDatabase(t *testing.T) {
	t.Setenv("LISTEN_ADDR", ":8080")
	t.Setenv("KAFKA_BROKER", "kafka:9094")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("HISTORY_ADDR", "history-service:50051")
	t.Setenv("NOTIFICATION_ADDR", "notification-service:50052")

	for role, name := range map[string]string{"ticket": "tickets_db", "history": "history_db", "notification": "notification_db"} {
		t.Run(role, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/"+name)
			stopped := errors.New("server stopped")
			err := RunCommand(role, func(ctx context.Context, cfg config.TicketConfig, pool *pgxpool.Pool) error {
				if ctx.Err() != nil || cfg.Role != role || pool.Config().ConnConfig.Database != name {
					t.Fatalf("unexpected startup: role=%s db=%s err=%v", cfg.Role, pool.Config().ConnConfig.Database, ctx.Err())
				}
				return stopped
			})
			if !errors.Is(err, stopped) {
				t.Fatalf("startup error = %v", err)
			}
		})
	}
}

// Если адрес gRPC не содержит порт, сервис не должен начинать чтение Kafka.
func TestProjectionRejectsInvalidListenAddress(t *testing.T) {
	server := grpc.NewServer()
	t.Cleanup(server.Stop)
	settings := config.TicketConfig{Role: "history", ListenAddress: "localhost"}
	err := serveProjection(t.Context(), server, settings, nil)
	var addressError *net.AddrError
	if !errors.As(err, &addressError) {
		t.Fatalf("expected a listen address error, got %v", err)
	}
}

// При ошибке конфигурации не должны вызывать функцию запуска.
func TestRunCommandRejectsUnknownRole(t *testing.T) {
	err := RunCommand("unknown", func(context.Context, config.TicketConfig, *pgxpool.Pool) error {
		t.Fatal("started an unknown service")
		return nil
	})
	if err == nil {
		t.Fatal("expected invalid role error")
	}
}

// Имитируем отказ базы до подключения. Каждый сервис должен вернуть ошибку создания таблиц.
func TestServicesStopOnDatabaseFailure(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://admin@postgres:5432/test")
	if err != nil {
		t.Fatal(err)
	}
	offline := errors.New("database offline")
	cfg.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return offline }
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for name, run := range map[string]func(context.Context, config.TicketConfig, *pgxpool.Pool) error{
		"ticket": RunTicket, "history": RunHistory, "notification": RunNotification,
	} {
		t.Run(name, func(t *testing.T) {
			if err := run(t.Context(), config.TicketConfig{Role: name}, pool); !errors.Is(err, offline) {
				t.Fatalf("expected database error, got %v", err)
			}
		})
	}
}

// Перед закрытием пула нужно дождаться завершения фонового обработчика.
func TestStopWorkerWaitsForCleanup(t *testing.T) {
	finished := make(chan struct{})
	stop := startWorker(t.Context(), func(ctx context.Context) {
		<-ctx.Done()
		close(finished)
	})
	stop()
	select {
	case <-finished:
	default:
		t.Fatal("stop returned before worker cleanup")
	}
	if t.Context().Err() != nil {
		t.Fatal("worker canceled parent context")
	}
}
