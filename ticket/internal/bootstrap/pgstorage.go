package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sssanchous/ticket-system/ticket/config"
	"github.com/Sssanchous/ticket-system/ticket/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg config.Config) (pgstorage.TicketStorage, func(), error) {
	address, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (address.Scheme != "postgres" && address.Scheme != "postgresql") || address.Hostname() == "" {
		return pgstorage.TicketStorage{}, nil, errors.New("invalid PostgreSQL URL")
	}
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return pgstorage.TicketStorage{}, nil, errors.New("invalid PostgreSQL connection settings")
	}

	store, err := pgstorage.NewTicketStorage(ctx, db)
	if err != nil {
		db.Close()
		return pgstorage.TicketStorage{}, nil, fmt.Errorf("init ticket storage: %w", err)
	}
	return store, db.Close, nil
}
