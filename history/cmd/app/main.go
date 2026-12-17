package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Sssanchous/ticket-system/history/config"
	"github.com/Sssanchous/ticket-system/history/internal/bootstrap"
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

	service := bootstrap.InitHistoryService(store)
	processor := bootstrap.InitTicketEventProcessor(service)
	consumer := bootstrap.InitHistoryConsumer(cfg.KafkaBroker, processor)
	server := bootstrap.InitHistoryAPI(service)
	return bootstrap.AppRun(ctx, cfg.ListenAddress, server, consumer)
}
