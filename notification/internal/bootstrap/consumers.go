package bootstrap

import (
	"github.com/Sssanchous/ticket-system/notification/internal/consumer/ticket_event_consumer"
	"github.com/Sssanchous/ticket-system/notification/internal/services/processors/ticket_event_processor"
)

// группа читает каждое событие независимо от второго сервиса
func InitNotificationConsumer(broker string, processor *ticketeventprocessor.TicketEventProcessor) *ticketeventconsumer.TicketConsumer {
	return ticketeventconsumer.NewTicketConsumer(broker, "notification", processor)
}
