package ticket_service_api

import (
	"context"

	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

func (handler *TicketServiceAPI) ChangeStatus(ctx context.Context, request *pb.ChangeStatusRequest) (*pbmodels.Ticket, error) {
	ticket, err := handler.service.ChangeTicketStatus(ctx, request.GetId(), request.GetChange().GetStatus())
	if err != nil {
		return nil, responseError(err)
	}
	return ticketResponse(ticket), nil
}
