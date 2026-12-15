package bootstrap

import (
	"google.golang.org/grpc"

	ticketapi "ticket-system/internal/api/ticket_api"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/historyservice"
)

// один сервис истории обрабатывает запросы gRPC и события Kafka
func initHistoryService(storage historyservice.Storage) (historyservice.Service, *grpc.Server) {
	service := historyservice.New(storage)
	handler := ticketapi.NewHistory(service)
	server := grpc.NewServer()
	pb.RegisterHistoryServiceServer(server, handler)
	return service, server
}
