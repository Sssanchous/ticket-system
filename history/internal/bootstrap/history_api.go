package bootstrap

import (
	"google.golang.org/grpc"

	"github.com/Sssanchous/ticket-system/history/internal/api/history_service_api"
	pb "github.com/Sssanchous/ticket-system/history/internal/pb/history_api"
	"github.com/Sssanchous/ticket-system/history/internal/services/historyService"
)

func InitHistoryAPI(service *historyService.HistoryService) *grpc.Server {
	grpcServer := grpc.NewServer()
	pb.RegisterHistoryServiceServer(grpcServer, history_service_api.NewHistoryServiceAPI(service))
	return grpcServer
}
