package config

import (
	"strings"
	"testing"
)

// проверяем, что сервису истории не нужны адреса Redis и других сервисов
func TestHistoryNeedsOnlyPostgresAndKafka(test *testing.T) {
	test.Setenv("APP_SERVICE", "history")
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/history_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":50051")
	test.Setenv("REDIS_ADDR", "")
	test.Setenv("HISTORY_ADDR", "")
	test.Setenv("NOTIFICATION_ADDR", "")

	settings, err := LoadAndValidate()
	if err != nil {
		test.Fatal(err)
	}
	if got := settings.Database.ConnConfig.Database; got != "history_db" {
		test.Fatalf("database = %q", got)
	}
}

// проверяем, что сервис заявок требует адрес сервиса уведомлений
func TestTicketNeedsNotificationAddress(test *testing.T) {
	test.Setenv("APP_SERVICE", "ticket")
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/tickets_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":8080")
	test.Setenv("REDIS_ADDR", "redis:6379")
	test.Setenv("HISTORY_ADDR", "history-service:50051")
	test.Setenv("NOTIFICATION_ADDR", "")

	if _, err := LoadAndValidate(); err == nil || !strings.Contains(err.Error(), "NOTIFICATION_ADDR") {
		test.Fatalf("expected NOTIFICATION_ADDR error, got %v", err)
	}
}
