package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sssanchous/ticket-system/notification/config"
	"github.com/Sssanchous/ticket-system/notification/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg config.Config) (pgstorage.NotificationStorage, func(), error) {
	address, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (address.Scheme != "postgres" && address.Scheme != "postgresql") || address.Hostname() == "" {
		return pgstorage.NotificationStorage{}, nil, errors.New("invalid PostgreSQL URL")
	}
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return pgstorage.NotificationStorage{}, nil, errors.New("invalid PostgreSQL connection settings")
	}

	store, err := pgstorage.NewNotificationStorage(ctx, db)
	if err != nil {
		db.Close()
		return pgstorage.NotificationStorage{}, nil, fmt.Errorf("init notification storage: %w", err)
	}
	return store, db.Close, nil
}
