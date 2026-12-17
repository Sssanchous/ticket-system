package notificationService

import (
	"context"
	"fmt"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

type Storage interface {
	SaveNotification(ctx context.Context, notification models.Notification) error
	ListTicketNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error)
}

type NotificationService struct {
	storage Storage
}

func NewNotificationService(storage Storage) *NotificationService {
	return &NotificationService{storage: storage}
}

func (service *NotificationService) CreateNotification(ctx context.Context, event models.TicketEvent) error {
	if err := ValidateEvent(event); err != nil {
		return err
	}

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

func (service *NotificationService) GetNotifications(ctx context.Context, ticketID int64) ([]models.Notification, error) {
	if err := validateTicketID(ticketID); err != nil {
		return nil, err
	}
	return service.storage.ListTicketNotifications(ctx, ticketID)
}
