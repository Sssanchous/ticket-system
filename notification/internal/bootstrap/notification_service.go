package bootstrap

import "github.com/Sssanchous/ticket-system/notification/internal/services/notificationService"

func InitNotificationService(store notificationService.Storage) *notificationService.NotificationService {
	return notificationService.NewNotificationService(store)
}
