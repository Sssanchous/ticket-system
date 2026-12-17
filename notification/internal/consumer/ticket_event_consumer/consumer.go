package ticketeventconsumer

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

type eventProcessor interface {
	Handle(ctx context.Context, data []byte) error
}

type TicketConsumer struct {
	config    kafka.ReaderConfig
	processor eventProcessor
}

func NewTicketConsumer(broker, group string, processor eventProcessor) *TicketConsumer {
	return &TicketConsumer{
		config: kafka.ReaderConfig{
			Brokers:     []string{broker},
			GroupID:     group,
			Topic:       models.TicketEventsTopic,
			StartOffset: kafka.FirstOffset,
			MaxWait:     time.Second,
		},
		processor: processor,
	}
}
