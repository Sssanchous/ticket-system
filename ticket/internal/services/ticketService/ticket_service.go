package ticketService

import (
	"context"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

type TicketStorage interface {
	CreateTicket(ctx context.Context, title, description string) (models.Ticket, error)
	ListTickets(ctx context.Context) ([]models.Ticket, error)
	GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error)
	ChangeTicketStatus(ctx context.Context, ticketID int64, previousStatus, newStatus string) (models.Ticket, error)
}

type TicketCache interface {
	GetCachedTicket(ctx context.Context, ticketID int64) (models.Ticket, bool, error)
	CacheTicket(ctx context.Context, ticket models.Ticket) error
}

type HistoryClient interface {
	GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error)
}

type NotificationClient interface {
	GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

type TicketService struct {
	storage       TicketStorage
	cache         TicketCache
	history       HistoryClient
	notifications NotificationClient
}

func NewTicketService(storage TicketStorage, cache TicketCache, history HistoryClient, notifications NotificationClient) *TicketService {
	return &TicketService{
		storage:       storage,
		cache:         cache,
		history:       history,
		notifications: notifications,
	}
}
