package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sssanchous/ticket-system/history/config"
	"github.com/Sssanchous/ticket-system/history/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg config.Config) (pgstorage.HistoryStorage, func(), error) {
	address, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (address.Scheme != "postgres" && address.Scheme != "postgresql") || address.Hostname() == "" {
		return pgstorage.HistoryStorage{}, nil, errors.New("invalid PostgreSQL URL")
	}
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return pgstorage.HistoryStorage{}, nil, errors.New("invalid PostgreSQL connection settings")
	}

	store, err := pgstorage.NewHistoryStorage(ctx, db)
	if err != nil {
		db.Close()
		return pgstorage.HistoryStorage{}, nil, fmt.Errorf("init history storage: %w", err)
	}
	return store, db.Close, nil
}
