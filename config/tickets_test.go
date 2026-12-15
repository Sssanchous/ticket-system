package config

import (
	"strings"
	"testing"
)

// проверяем, что сервису истории не нужны адреса Redis и других сервисов
func TestHistoryNeedsOnlyPostgresAndKafka(test *testing.T) {
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/history_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":50051")
	test.Setenv("REDIS_ADDR", "")
	test.Setenv("HISTORY_ADDR", "")
	test.Setenv("NOTIFICATION_ADDR", "")

	settings, err := LoadAndValidate("history")
	if err != nil {
		test.Fatal(err)
	}
	if got := settings.Database.ConnConfig.Database; got != "history_db" {
		test.Fatalf("database = %q", got)
	}
}

// проверяем, что сервис заявок требует адрес сервиса уведомлений
func TestTicketNeedsNotificationAddress(test *testing.T) {
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/tickets_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":8080")
	test.Setenv("REDIS_ADDR", "redis:6379")
	test.Setenv("HISTORY_ADDR", "history-service:50051")
	test.Setenv("NOTIFICATION_ADDR", "")

	if _, err := LoadAndValidate("ticket"); err == nil || !strings.Contains(err.Error(), "NOTIFICATION_ADDR") {
		test.Fatalf("expected NOTIFICATION_ADDR error, got %v", err)
	}
}

// консюмер уведомлений использует свою группу и базу
func TestNotificationSettings(test *testing.T) {
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/notification_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":50052")
	settings, err := LoadAndValidate("notification")
	if err != nil {
		test.Fatal(err)
	}
	if settings.Role != "notification" || settings.Database.ConnConfig.Database != "notification_db" {
		test.Fatal("unexpected notification configuration")
	}
}
