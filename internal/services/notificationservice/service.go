package notificationservice

import (
	"context"
	"fmt"

	"ticket-system/internal/models"
)

// хранилище принимает готовое уведомление и возвращает уведомления одной заявки
type Storage interface {
	SaveNotification(ctx context.Context, notification models.Notification) error
	ListTicketNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

type Service struct {
	storage Storage
}

func New(storage Storage) Service {
	return Service{storage: storage}
}

// проверяем ID перед чтением уведомлений по gRPC
func (service Service) GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	if ticketID <= 0 {
		return nil, models.ErrInvalidID
	}
	return service.storage.ListTicketNotifications(ctx, ticketID)
}

// для каждого события Kafka формируем уведомление с текстом и временем события
func (service Service) HandleTicketEvent(ctx context.Context, event models.TicketEvent) error {
	notification := models.Notification{
		EventID:   event.ID,
		TicketID:  event.TicketID,
		Message:   notificationMessage(event),
		CreatedAt: event.CreatedAt,
	}
	return service.storage.SaveNotification(ctx, notification)
}

func notificationMessage(event models.TicketEvent) string {
	if event.Type == models.TicketCreated {
		return fmt.Sprintf("Заявка №%d создана", event.TicketID)
	}
	return fmt.Sprintf("Статус заявки №%d изменён с %s на %s", event.TicketID, event.OldStatus, event.NewStatus)
}
