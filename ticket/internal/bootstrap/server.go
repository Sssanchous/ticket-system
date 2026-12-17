package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/Sssanchous/ticket-system/ticket/config"
	"github.com/Sssanchous/ticket-system/ticket/internal/pb/swagger"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
	"github.com/Sssanchous/ticket-system/ticket/internal/producer"
)

func AppRun(ctx context.Context, cfg config.Config, grpcServer *grpc.Server, publisher *producer.TicketProducer) error {
	listener, err := net.Listen("tcp", cfg.TicketGRPCAddress)
	if err != nil {
		return err
	}
	defer listener.Close()

	// шлюз остаётся подключённым, пока не завершатся последние http запросы
	gatewayCtx, closeGateway := context.WithCancel(context.Background())
	defer closeGateway()
	httpServer, err := newGatewayServer(gatewayCtx, cfg.ListenAddress, listener.Addr().(*net.TCPAddr))
	if err != nil {
		return err
	}

	stopProducer := startWorker(ctx, publisher.Publish)
	defer stopProducer()
	return serve(ctx, listener, grpcServer, httpServer)
}

func newGatewayServer(ctx context.Context, address string, grpcAddr *net.TCPAddr) (*http.Server, error) {
	// шлюз обращается к сервису заявок в том же контейнере
	endpoint := grpcAddr.String()
	if grpcAddr.IP.IsUnspecified() {
		endpoint = net.JoinHostPort("127.0.0.1", strconv.Itoa(grpcAddr.Port))
	}
	router, err := ticketRouter(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return &http.Server{
		Addr:              address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}, nil
}

func serve(ctx context.Context, listener net.Listener, grpcServer *grpc.Server, httpServer *http.Server) error {
	defer grpcServer.Stop()
	result := make(chan error, 2)
	go func() { result <- grpcServer.Serve(listener) }()
	go func() { result <- httpServer.ListenAndServe() }()
	slog.Info("starting ticket service", "http", httpServer.Addr, "grpc", listener.Addr())

	var err error
	select {
	case err = <-result:
	case <-ctx.Done():
	}

	shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if shutdownErr := httpServer.Shutdown(shutdown); shutdownErr != nil {
		_ = httpServer.Close()
		return errors.Join(err, shutdownErr)
	}
	return err
}

func ticketRouter(ctx context.Context, endpoint string, options ...grpc.DialOption) (http.Handler, error) {
	router := chi.NewRouter()
	router.Get("/swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(swagger.TicketSpec)
	})
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))

	gateway := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
	}))
	options = append(options, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err := pb.RegisterTicketServiceHandlerFromEndpoint(ctx, gateway, endpoint, options); err != nil {
		return nil, err
	}
	router.Mount("/", gateway)
	return router, nil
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
