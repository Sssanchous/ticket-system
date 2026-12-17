package ticket_service_api

import (
	"context"

	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func (handler *TicketServiceAPI) CreateTicket(ctx context.Context, request *pb.CreateTicketRequest) (*pbmodels.Ticket, error) {
	ticket, err := handler.service.CreateTicket(ctx, request.GetTitle(), request.GetDescription())
	if err != nil {
		return nil, responseError(err)
	}
	return ticketResponse(ticket), nil
}
