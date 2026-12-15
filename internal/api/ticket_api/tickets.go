package ticketapi

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

// обработчик запросов к заявкам
type Tickets struct {
	pb.UnimplementedTicketServiceServer
	ticketService      ticketservice.Service
	historyClient      pb.HistoryServiceClient
	notificationClient pb.NotificationServiceClient
}

// создаём обработчик API и даём ему доступ к заявкам, истории и уведомлениям
func NewTickets(ticketService ticketservice.Service, historyClient pb.HistoryServiceClient, notificationClient pb.NotificationServiceClient) Tickets {
	return Tickets{
		ticketService:      ticketService,
		historyClient:      historyClient,
		notificationClient: notificationClient,
	}
}

// передаём сервису заголовок и описание новой заявки
func (handler Tickets) CreateTicket(ctx context.Context, request *pb.CreateTicketRequest) (*pb.Ticket, error) {
	ticket, err := handler.ticketService.CreateTicket(ctx, request.GetTitle(), request.GetDescription())
	if err != nil {
		return nil, ticketError(err)
	}
	return ticketResponse(ticket), nil
}

// получаем список заявок и собираем ответ для клиента
func (handler Tickets) ListTickets(ctx context.Context, _ *pb.ListTicketsRequest) (*pb.ListTicketsResponse, error) {
	tickets, err := handler.ticketService.ListTickets(ctx)
	if err != nil {
		return nil, ticketError(err)
	}
	response := &pb.ListTicketsResponse{Tickets: make([]*pb.Ticket, 0, len(tickets))}
	for _, ticket := range tickets {
		response.Tickets = append(response.Tickets, ticketResponse(ticket))
	}
	return response, nil
}

// запрашиваем у сервиса заявку по ID из запроса
func (handler Tickets) GetTicket(ctx context.Context, request *pb.TicketRequest) (*pb.Ticket, error) {
	ticket, err := handler.ticketService.GetTicket(ctx, request.GetId())
	if err != nil {
		return nil, ticketError(err)
	}
	return ticketResponse(ticket), nil
}

// передаём сервису ID заявки и новый статус
func (handler Tickets) ChangeStatus(ctx context.Context, request *pb.ChangeStatusRequest) (*pb.Ticket, error) {
	ticket, err := handler.ticketService.ChangeTicketStatus(ctx, request.GetId(), request.GetChange().GetStatus())
	if err != nil {
		return nil, ticketError(err)
	}
	return ticketResponse(ticket), nil
}

// проверяем, что заявка существует, и запрашиваем её историю по gRPC
func (handler Tickets) GetHistory(ctx context.Context, request *pb.TicketRequest) (*pb.GetHistoryResponse, error) {
	ticketID := request.GetId()
	if _, err := handler.ticketService.GetTicket(ctx, ticketID); err != nil {
		return nil, ticketError(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return handler.historyClient.GetHistory(ctx, &pb.EventsRequest{TicketId: ticketID})
}

// проверяем, что заявка существует, и запрашиваем уведомления по gRPC
func (handler Tickets) GetNotifications(ctx context.Context, request *pb.TicketRequest) (*pb.GetNotificationsResponse, error) {
	ticketID := request.GetId()
	if _, err := handler.ticketService.GetTicket(ctx, ticketID); err != nil {
		return nil, ticketError(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return handler.notificationClient.GetNotifications(ctx, &pb.EventsRequest{TicketId: ticketID})
}

// переносим данные заявки в формат ответа protobuf
func ticketResponse(ticket models.Ticket) *pb.Ticket {
	return &pb.Ticket{
		Id:          ticket.ID,
		Title:       ticket.Title,
		Description: ticket.Description,
		Status:      ticket.Status,
		CreatedAt:   timestamppb.New(ticket.CreatedAt),
		UpdatedAt:   timestamppb.New(ticket.UpdatedAt),
	}
}

// подбираем код gRPC и сообщение об ошибке для клиента
func ticketError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, models.ErrInvalidID), errors.Is(err, ticketservice.ErrInvalidStatus),
		errors.Is(err, ticketservice.ErrInvalidTitle):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrTransition):
		return status.Error(codes.Aborted, models.ErrTransition.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, models.ErrNotFound.Error())
	case errors.Is(err, ticketservice.ErrCache):
		slog.Warn("ticket cache", "error", err)
		return status.Error(codes.Unavailable, ticketservice.ErrCache.Error())
	default:
		slog.Error("ticket storage", "error", err)
		return status.Error(codes.Internal, "storage operation failed")
	}
}
