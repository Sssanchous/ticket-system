package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	DatabaseURL   string `yaml:"database_url"`
	ListenAddress string `yaml:"listen_addr"`
	KafkaBroker   string `yaml:"kafka_broker"`
}

func LoadConfig() (Config, error) {
	path := os.Getenv("CONFIG_PATH")
	defaultFile := path == ""
	if defaultFile {
		path = "config.yaml"
	}
	data, err := os.ReadFile(path)
	// без локального файла настройки можно передать через окружение
	if err != nil && (!defaultFile || !errors.Is(err, os.ErrNotExist)) {
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode %s: %w", path, err)
	}
	cfg.applyEnv()
	return cfg, cfg.validate()
}

// переменные окружения имеют приоритет над yaml
func (cfg *Config) applyEnv() {
	cfg.DatabaseURL = env("DATABASE_URL", cfg.DatabaseURL)
	cfg.ListenAddress = env("LISTEN_ADDR", cfg.ListenAddress)
	cfg.KafkaBroker = env("KAFKA_BROKER", cfg.KafkaBroker)
}

func env(name, fallback string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}
	return fallback
}

func (cfg Config) validate() error {
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	addresses := map[string]string{
		"LISTEN_ADDR":  cfg.ListenAddress,
		"KAFKA_BROKER": cfg.KafkaBroker,
	}
	for name, address := range addresses {
		host, port, err := net.SplitHostPort(address)
		listen := name == "LISTEN_ADDR"
		if err != nil || strings.ContainsAny(host, " \t\r\n") || (host == "" && !listen) {
			return fmt.Errorf("%s must contain a host and port", name)
		}
		number, err := strconv.ParseUint(port, 10, 16)
		if err != nil || number == 0 {
			return fmt.Errorf("%s must have a port between 1 and 65535", name)
		}
	}
	return nil
}
