package ticketservice

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"ticket-system/internal/models"
)

var (
	ErrInvalidID     = errors.New("ticket id must be positive")
	ErrInvalidTitle  = errors.New("title must contain 1 to 200 characters")
	ErrInvalidStatus = errors.New("status must be new, in_progress or closed")
	ErrCache         = errors.New("ticket cache unavailable")
)

type TicketStorage interface {
	CreateTicket(ctx context.Context, title, description string) (models.Ticket, error)
	ListTickets(ctx context.Context) ([]models.Ticket, error)
	GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error)
	ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error)
}

type TicketCache interface {
	GetCachedTicket(ctx context.Context, ticketID int64) (models.Ticket, bool, error)
	CacheTicket(ctx context.Context, ticket models.Ticket) error
}

type Service struct {
	storage TicketStorage
	cache   TicketCache
}

func New(storage TicketStorage, cache TicketCache) Service {
	return Service{storage: storage, cache: cache}
}

func (service Service) CreateTicket(ctx context.Context, title, description string) (models.Ticket, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return models.Ticket{}, ErrInvalidTitle
	}
	return service.storage.CreateTicket(ctx, title, strings.TrimSpace(description))
}

func (service Service) ListTickets(ctx context.Context) ([]models.Ticket, error) {
	return service.storage.ListTickets(ctx)
}

func (service Service) GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error) {
	if ticketID <= 0 {
		return models.Ticket{}, ErrInvalidID
	}
	cachedTicket, found, err := service.cache.GetCachedTicket(ctx, ticketID)
	if err != nil {
		return models.Ticket{}, errors.Join(ErrCache, err)
	}
	if found && cachedTicket.Status == models.StatusClosed {
		return cachedTicket, nil
	}

	ticket, err := service.storage.GetTicket(ctx, ticketID)
	if err != nil {
		return models.Ticket{}, err
	}
	// В кэше храним только закрытые заявки: их статус уже не изменится.
	if ticket.Status != models.StatusClosed {
		return ticket, nil
	}
	if err := service.cache.CacheTicket(ctx, ticket); err != nil {
		return models.Ticket{}, errors.Join(ErrCache, err)
	}
	return ticket, nil
}

func (service Service) ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error) {
	if ticketID <= 0 {
		return models.Ticket{}, ErrInvalidID
	}
	switch status {
	case models.StatusNew, models.StatusInProgress, models.StatusClosed:
		return service.storage.ChangeTicketStatus(ctx, ticketID, status)
	default:
		return models.Ticket{}, ErrInvalidStatus
	}
}
