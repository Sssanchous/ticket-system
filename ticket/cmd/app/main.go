package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Sssanchous/ticket-system/ticket/config"
	"github.com/Sssanchous/ticket-system/ticket/internal/bootstrap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	store, closeDB, err := bootstrap.InitPGStorage(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeDB()

	cache := bootstrap.InitRedis(cfg.RedisAddress)
	defer cache.Close()

	historyConn, err := bootstrap.InitGRPCClient(cfg.HistoryAddress)
	if err != nil {
		return err
	}
	defer historyConn.Close()

	notificationConn, err := bootstrap.InitGRPCClient(cfg.NotificationAddress)
	if err != nil {
		return err
	}
	defer notificationConn.Close()

	service := bootstrap.InitTicketService(store, cache, historyConn, notificationConn)
	publisher := bootstrap.InitTicketProducer(cfg.KafkaBroker, store)
	server := bootstrap.InitTicketsAPI(service)
	return bootstrap.AppRun(ctx, cfg, server, publisher)
}
