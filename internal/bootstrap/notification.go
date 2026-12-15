package bootstrap

import (
	"google.golang.org/grpc"

	ticketapi "ticket-system/internal/api/ticket_api"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/notificationservice"
)

// один сервис уведомлений обрабатывает запросы gRPC и события Kafka
func initNotificationService(storage notificationservice.Storage) (notificationservice.Service, *grpc.Server) {
	service := notificationservice.New(storage)
	handler := ticketapi.NewNotifications(service)
	server := grpc.NewServer()
	pb.RegisterNotificationServiceServer(server, handler)
	return service, server
}
