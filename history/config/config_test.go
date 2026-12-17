package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryNeedsOnlyPostgresAndKafka(test *testing.T) {
	test.Setenv("DATABASE_URL", "postgres://admin@postgres:5432/history_db")
	test.Setenv("KAFKA_BROKER", "kafka:9094")
	test.Setenv("LISTEN_ADDR", ":50051")
	test.Setenv("REDIS_ADDR", "")
	test.Setenv("HISTORY_ADDR", "")
	test.Setenv("NOTIFICATION_ADDR", "")

	settings, err := LoadConfig()
	if err != nil {
		test.Fatal(err)
	}
	if got := settings.DatabaseURL; got != "postgres://admin@postgres:5432/history_db" {
		test.Fatalf("database = %q", got)
	}
}

func TestLoadConfigFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("KAFKA_BROKER", "override:9094")
	data := `kafka_broker: kafka:9094
database_url: postgres://admin@postgres:5432/example_db
listen_addr: ":50111"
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
