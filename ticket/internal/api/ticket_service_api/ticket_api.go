package ticket_service_api

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
	pbmodels "github.com/Sssanchous/ticket-system/ticket/internal/pb/models"
	pb "github.com/Sssanchous/ticket-system/ticket/internal/pb/ticket_api"
)

type ticketService interface {
	CreateTicket(ctx context.Context, title, description string) (models.Ticket, error)
	ListTickets(ctx context.Context) ([]models.Ticket, error)
	GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error)
	ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error)
	GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
	GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

type TicketServiceAPI struct {
	pb.UnimplementedTicketServiceServer
	service ticketService
}

func NewTicketServiceAPI(service ticketService) *TicketServiceAPI {
	return &TicketServiceAPI{service: service}
}

func eventTimestamp(createdAt *time.Time) *timestamppb.Timestamp {
	if createdAt == nil {
		return nil
	}
	return timestamppb.New(*createdAt)
}

func ticketResponse(ticket models.Ticket) *pbmodels.Ticket {
	return &pbmodels.Ticket{
		Id:          ticket.ID,
		Title:       ticket.Title,
		Description: ticket.Description,
		Status:      ticket.Status,
		CreatedAt:   timestamppb.New(ticket.CreatedAt),
		UpdatedAt:   timestamppb.New(ticket.UpdatedAt),
	}
}

func responseError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, models.ErrInvalidID), errors.Is(err, models.ErrInvalidStatus),
		errors.Is(err, models.ErrInvalidTitle), errors.Is(err, models.ErrInvalidText):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrTransition):
		return status.Error(codes.Aborted, models.ErrTransition.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, models.ErrNotFound.Error())
	default:
		slog.Error("storage operation failed", "error", err)
		return status.Error(codes.Internal, "storage operation failed")
	}
}
