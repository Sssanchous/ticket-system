package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTicketNeedsNotificationAddress(test *testing.T) {
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/tickets_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":8080")
	test.Setenv("REDIS_ADDR", "redis:6379")
	test.Setenv("HISTORY_ADDR", "history-service:50051")
	test.Setenv("NOTIFICATION_ADDR", "")

	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "NOTIFICATION_ADDR") {
		test.Fatalf("expected NOTIFICATION_ADDR error, got %v", err)
	}
}

func TestTicketGRPCAddress(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/tickets_db")
	t.Setenv("KAFKA_BROKER", "kafka:9094")
	t.Setenv("LISTEN_ADDR", ":8080")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("HISTORY_ADDR", "history-service:50051")
	t.Setenv("NOTIFICATION_ADDR", "notification-service:50052")
	for value, expected := range map[string]string{"": ":50053", "127.0.0.1:50054": "127.0.0.1:50054"} {
		t.Setenv("TICKET_GRPC_ADDR", value)
		cfg, err := LoadConfig()
		if err != nil || cfg.TicketGRPCAddress != expected || cfg.DatabaseURL != "postgres://admin@postgres:5432/tickets_db" {
			t.Fatalf("grpc address %q: %q, err=%v", value, cfg.TicketGRPCAddress, err)
		}
	}
	t.Setenv("TICKET_GRPC_ADDR", ":0")
	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "TICKET_GRPC_ADDR") {
		t.Fatalf("invalid port: %v", err)
	}
}

func TestLoadConfigFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("KAFKA_BROKER", "override:9094")
	data := `kafka_broker: kafka:9094
database_url: postgres://admin@postgres:5432/example_db
listen_addr: ":50111"
grpc_addr: ":50053"
redis_addr: redis:6379
history_addr: history:50051
notification_addr: notification:50052
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://admin@postgres:5432/example_db" || cfg.ListenAddress != ":50111" || cfg.KafkaBroker != "override:9094" {
		t.Fatal("unexpected service configuration")
	}
}

func TestLoadConfigFailsForMissingOrInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("CONFIG_PATH", path)
	if _, err := LoadConfig(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing config: %v", err)
	}
	if err := os.WriteFile(path, []byte("broken: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected invalid YAML error")
	}
}

func TestRequiredSettings(t *testing.T) {
	t.Setenv("CONFIG_PATH", "../config.yaml")
	t.Setenv("DATABASE_URL", "")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("accepted empty database URL")
	}
	t.Setenv("DATABASE_URL", "postgres://admin@postgres/db")
	for _, address := range []string{":9094", "kafka:0", "kafka:65536", "kafka:abc", "bad host:9094"} {
		t.Setenv("KAFKA_BROKER", address)
		if _, err := LoadConfig(); err == nil {
			t.Errorf("accepted broker address %q", address)
		}
	}
}
