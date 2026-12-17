package ticket_service_api

import (
	"context"

	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func (handler *TicketServiceAPI) ListTickets(ctx context.Context, _ *pb.ListTicketsRequest) (*pb.ListTicketsResponse, error) {
	tickets, err := handler.service.ListTickets(ctx)
	if err != nil {
		return nil, responseError(err)
	}
	response := &pb.ListTicketsResponse{Tickets: make([]*pbmodels.Ticket, 0, len(tickets))}
	for _, ticket := range tickets {
		response.Tickets = append(response.Tickets, ticketResponse(ticket))
	}
	return response, nil
}
