package bootstrap

import (
	"github.com/Sssanchous/ticket-system/notification/internal/services/notificationService"
	"github.com/Sssanchous/ticket-system/notification/internal/services/processors/ticket_event_processor"
)

func InitTicketEventProcessor(service *notificationService.NotificationService) *ticketeventprocessor.TicketEventProcessor {
	return ticketeventprocessor.NewTicketEventProcessor(service)
}
