package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"

	"google.golang.org/grpc"

	"ticket-system/config"
	"ticket-system/internal/events/consumer"
	"ticket-system/internal/models"
)

// запускаем Kafka-консюмер и gRPC-сервер выбранного сервиса
func serveProjection(ctx context.Context, server *grpc.Server, settings config.TicketConfig, handleEvent func(context.Context, models.TicketEvent) error) error {
	listener, err := net.Listen("tcp", settings.ListenAddress)
	if err != nil {
		return err
	}
	defer listener.Close()

	stopConsumer := startWorker(ctx, func(ctx context.Context) {
		consumer.ConsumeTickets(ctx, settings.KafkaBroker, settings.Role, handleEvent)
	})
	defer stopConsumer()
	stopServerOnCancel := context.AfterFunc(ctx, server.Stop)
	defer stopServerOnCancel()

	slog.Info("starting gRPC service", "service", settings.Role, "address", settings.ListenAddress)
	err = server.Serve(listener)
	if errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}
