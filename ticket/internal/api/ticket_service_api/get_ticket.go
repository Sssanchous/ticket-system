package ticket_service_api

import (
	"context"

	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func (handler *TicketServiceAPI) GetTicket(ctx context.Context, request *pb.TicketRequest) (*pbmodels.Ticket, error) {
	ticket, err := handler.service.GetTicket(ctx, request.GetId())
	if err != nil {
		return nil, responseError(err)
	}
	return ticketResponse(ticket), nil
}
