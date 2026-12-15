package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketConfig struct {
	Role                string
	Database            *pgxpool.Config
	KafkaBroker         string
	RedisAddress        string
	HistoryAddress      string
	NotificationAddress string
	ListenAddress       string
}

// читаем переменные окружения и проверяем настройки выбранного сервиса
func LoadAndValidate() (TicketConfig, error) {
	role := os.Getenv("APP_SERVICE")
	requiredAddresses := []string{"LISTEN_ADDR", "KAFKA_BROKER"}
	switch role {
	case "ticket":
		requiredAddresses = append(requiredAddresses, "REDIS_ADDR", "HISTORY_ADDR", "NOTIFICATION_ADDR")
	case "history", "notification":
		// Этим сервисам достаточно адресов прослушивания и Kafka.
	default:
		return TicketConfig{}, fmt.Errorf("unknown APP_SERVICE %q", role)
	}
	// проверяем адреса, которые нужны этой роли
	addresses := make(map[string]string)
	for _, name := range requiredAddresses {
		address := os.Getenv(name)
		if err := validateAddress(name, address); err != nil {
			return TicketConfig{}, err
		}
		addresses[name] = address
	}
	database, err := parseDatabaseURL(os.Getenv("DATABASE_URL"))
	if err != nil {
		return TicketConfig{}, err
	}
	return TicketConfig{
		Role:                role,
		Database:            database,
		ListenAddress:       addresses["LISTEN_ADDR"],
		KafkaBroker:         addresses["KAFKA_BROKER"],
		RedisAddress:        addresses["REDIS_ADDR"],
		HistoryAddress:      addresses["HISTORY_ADDR"],
		NotificationAddress: addresses["NOTIFICATION_ADDR"],
	}, nil
}

// Проверяем строку подключения к PostgreSQL
func parseDatabaseURL(address string) (*pgxpool.Config, error) {
	databaseURL, err := url.Parse(address)
	if err != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") || databaseURL.Hostname() == "" {
		return nil, errors.New("DATABASE_URL must be a PostgreSQL connection URL with a host")
	}
	database, err := pgxpool.ParseConfig(address)
	if err != nil {
		return nil, errors.New("DATABASE_URL contains invalid PostgreSQL connection settings")
	}
	return database, nil
}

// формат адреса и номер порта
func validateAddress(name, address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil || strings.ContainsAny(host, " \t\r\n") || (host == "" && name != "LISTEN_ADDR") {
		return fmt.Errorf("%s must contain a host and port", name)
	}
	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		return fmt.Errorf("%s must have a port between 1 and 65535", name)
	}
	return nil
}
