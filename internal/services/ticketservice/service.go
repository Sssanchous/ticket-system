package ticketservice

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"ticket-system/internal/models"
)

// ошибки проверки данных заявки
var (
	ErrInvalidID     = models.ErrInvalidID
	ErrInvalidTitle  = errors.New("title must contain 1 to 200 characters")
	ErrInvalidStatus = errors.New("status must be new, in_progress or closed")
)

// что должно уметь хранилище заявок
type TicketStorage interface {
	CreateTicket(ctx context.Context, title, description string) (models.Ticket, error)
	ListTickets(ctx context.Context) ([]models.Ticket, error)
	GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error)
	ChangeTicketStatus(ctx context.Context, ticketID int64, status string) (models.Ticket, error)
}

// какие методы нужны для чтения и записи заявок в кеше
type TicketCache interface {
	GetCachedTicket(ctx context.Context, ticketID int64) (models.Ticket, bool, error)
	CacheTicket(ctx context.Context, ticket models.Ticket) error
}

// сервис заявок использует хранилище и кеш
type Service struct {
	storage TicketStorage
	cache   TicketCache
}

// при создании сервиса передаём ему хранилище и кеш
func New(storage TicketStorage, cache TicketCache) Service {
	return Service{storage: storage, cache: cache}
}

// перед созданием заявки убираем пробелы по краям и проверяем длину заголовка
func (service Service) CreateTicket(ctx context.Context, title, description string) (models.Ticket, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return models.Ticket{}, ErrInvalidTitle
	}
	return service.storage.CreateTicket(ctx, title, strings.TrimSpace(description))
}

// запрашиваем все заявки напрямую из хранилища
func (service Service) ListTickets(ctx context.Context) ([]models.Ticket, error) {
	return service.storage.ListTickets(ctx)
}

// проверяем ID и сначала ищем заявку в Redis
func (service Service) GetTicket(ctx context.Context, ticketID int64) (models.Ticket, error) {
	if ticketID <= 0 {
		return models.Ticket{}, ErrInvalidID
	}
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

	// если в кеше нет закрытой заявки, читаем её из PostgreSQL
	ticket, err := service.storage.GetTicket(ctx, ticketID)
	if err != nil {
		return models.Ticket{}, err
	}

	// кешируем закрытую заявку, если Redis ответил на чтение
	if cacheAvailable && ticket.Status == models.StatusClosed {
		if err := service.cache.CacheTicket(ctx, ticket); err != nil {
			slog.WarnContext(ctx, "write ticket cache", "ticket_id", ticketID, "error", err)
		}
	}
	return ticket, nil
}

// проверяем ID и название статуса, а допустимость перехода проверяет хранилище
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
