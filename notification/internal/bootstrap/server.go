package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync"

	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/notification/internal/consumer/ticket_event_consumer"
)

func AppRun(ctx context.Context, address string, server *grpc.Server, subscriber *ticketeventconsumer.TicketConsumer) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()

	stopConsumer := startWorker(ctx, subscriber.Consume)
	defer stopConsumer()

	stop := context.AfterFunc(ctx, server.Stop)
	defer stop()
	slog.Info("starting gRPC service", "address", listener.Addr())
	err = server.Serve(listener)
	if errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}

// ждём остановки kafka перед закрытием пула базы
func startWorker(ctx context.Context, run func(context.Context)) func() {
	ctx, cancel := context.WithCancel(ctx)
	var worker sync.WaitGroup
	worker.Go(func() { run(ctx) })
	return func() {
		cancel()
		worker.Wait()
	}
}
