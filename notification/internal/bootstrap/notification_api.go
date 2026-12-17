package bootstrap

import (
	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/notification/internal/api/notification_service_api"
	pb "github.com/Sssanchous/ticket-system/notification/internal/pb/notification_api"
	"github.com/Sssanchous/ticket-system/notification/internal/services/notificationService"
)

func InitNotificationAPI(service *notificationService.NotificationService) *grpc.Server {
	grpcServer := grpc.NewServer()
	pb.RegisterNotificationServiceServer(grpcServer, notification_service_api.NewNotificationServiceAPI(service))
	return grpcServer
}
