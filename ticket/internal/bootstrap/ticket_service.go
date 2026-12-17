package bootstrap

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/Sssanchous/ticket-system/ticket/internal/clients/history"
	"github.com/Sssanchous/ticket-system/ticket/internal/clients/notification"
	"github.com/Sssanchous/ticket-system/ticket/internal/producer"
	"github.com/Sssanchous/ticket-system/ticket/internal/services/ticketService"
	"github.com/Sssanchous/ticket-system/ticket/internal/storage/redisstorage"
)

func InitRedis(address string) redisstorage.TicketCache {
	return redisstorage.NewTicketCache(address)
}

func InitGRPCClient(address string) (*grpc.ClientConn, error) {
	return grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
}

func InitTicketService(store ticketService.TicketStorage, cache ticketService.TicketCache,
	historyConn, notificationConn grpc.ClientConnInterface) *ticketService.TicketService {
	historyClient := history.NewClient(historyConn)
	notificationClient := notification.NewClient(notificationConn)
	return ticketService.NewTicketService(store, cache, historyClient, notificationClient)
}

func InitTicketProducer(broker string, store producer.TicketOutbox) *producer.TicketProducer {
	return producer.NewTicketProducer(broker, store)
}
