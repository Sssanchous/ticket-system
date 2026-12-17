package bootstrap

import "github.com/Sssanchous/ticket-system/history/internal/services/historyService"

func InitHistoryService(store historyService.Storage) *historyService.HistoryService {
	return historyService.NewHistoryService(store)
}
