package ticketService

import (
	"context"
	"log/slog"
	"strings"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

func (service *TicketService) CreateTicket(ctx context.Context, title, description string) (models.Ticket, error) {
	title = strings.TrimSpace(title)
	if err := validateTicketText(title, description); err != nil {
		return models.Ticket{}, err
	}
	return service.storage.CreateTicket(ctx, title, strings.TrimSpace(description))
}

func (service *TicketService) ListTickets(ctx context.Context) ([]models.Ticket, error) {
	return service.storage.ListTickets(ctx)
}

func (service *TicketService) GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error) {
	if err := validateTicketID(ticketID); err != nil {
		return models.Ticket{}, err
	}
	// закрытые заявки больше не меняются, поэтому их можно кешировать
	cacheAvailable := service.cache != nil
	if cacheAvailable {
		cachedTicket, found, err := service.cache.GetCachedTicket(ctx, ticketID)
		if err != nil {
			slog.WarnContext(ctx, "read ticket cache", "ticket_id", ticketID, "error", err)
			cacheAvailable = false
		} else if found && cachedTicket.Status == models.StatusClosed {
			return cachedTicket, nil
		}
	}

	ticket, err := service.storage.GetTicket(ctx, ticketID)
	if err != nil {
		return models.Ticket{}, err
	}

	if cacheAvailable && ticket.Status == models.StatusClosed {
		if err := service.cache.CacheTicket(ctx, ticket); err != nil {
			slog.WarnContext(ctx, "write ticket cache", "ticket_id", ticketID, "error", err)
		}
	}
	return ticket, nil
}

func (service *TicketService) ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error) {
	previousStatus, err := validateStatusChange(ticketID, status)
	if err != nil {
		return models.Ticket{}, err
	}
	return service.storage.ChangeTicketStatus(ctx, ticketID, previousStatus, status)
}

func (service *TicketService) GetHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	if _, err := service.GetTicket(ctx, ticketID); err != nil {
		return nil, err
	}
	return service.history.GetHistory(ctx, ticketID)
}

func (service *TicketService) GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	if _, err := service.GetTicket(ctx, ticketID); err != nil {
		return nil, err
	}
	return service.notifications.GetNotifications(ctx, ticketID)
}
