package bootstrap

import (
	"github.com/Sssanchous/ticket-system/history/internal/services/historyService"
	"github.com/Sssanchous/ticket-system/history/internal/services/processors/ticket_event_processor"
)

func InitTicketEventProcessor(service *historyService.HistoryService) *ticketeventprocessor.TicketEventProcessor {
	return ticketeventprocessor.NewTicketEventProcessor(service)
}
