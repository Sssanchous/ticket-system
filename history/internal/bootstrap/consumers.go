package bootstrap

import (
	"github.com/Sssanchous/ticket-system/history/internal/consumer/ticket_event_consumer"
	"github.com/Sssanchous/ticket-system/history/internal/services/processors/ticket_event_processor"
)

// группа читает каждое событие независимо от второго сервиса
func InitHistoryConsumer(broker string, processor *ticketeventprocessor.TicketEventProcessor) *ticketeventconsumer.TicketConsumer {
	return ticketeventconsumer.NewTicketConsumer(broker, "history", processor)
}
