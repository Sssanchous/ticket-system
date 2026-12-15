package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"ticket-system/config"
	"ticket-system/internal/bootstrap"
)

func main() {
	settings, err := config.LoadAndValidate()
	if err != nil {
		log.Fatal(err)
	}
	// останавливаем сервер и фоновые задачи по Ctrl+C или SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bootstrap.RunTicketApp(ctx, settings); err != nil {
		log.Fatal(err)
	}
}
