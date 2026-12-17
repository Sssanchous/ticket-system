package bootstrap

import (
	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/ticket/internal/api/ticket_service_api"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
	"github.com/Sssanchous/ticket-system/ticket/internal/services/ticketService"
)

func InitTicketsAPI(service *ticketService.TicketService) *grpc.Server {
	handler := ticket_service_api.NewTicketServiceAPI(service)
	grpcServer := grpc.NewServer()
	pb.RegisterTicketServiceServer(grpcServer, handler)
	return grpcServer
}
