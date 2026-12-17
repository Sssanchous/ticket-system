package ticketeventconsumer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
)

func (consumer *TicketConsumer) Consume(ctx context.Context) {
	// после сбоя читаем с последней подтверждённой позиции группы
	for ctx.Err() == nil {
		reader := kafka.NewReader(consumer.config)
		err := consumer.readTicketEvents(ctx, reader)
		_ = reader.Close()
		if ctx.Err() != nil {
			return
		}
		slog.Warn("retry ticket consumer", "group", consumer.config.GroupID, "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func (consumer *TicketConsumer) readTicketEvents(ctx context.Context, reader messageReader) error {
	// подтверждаем сообщение после обработки или при некорректном событии
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		err = consumer.processor.Handle(ctx, message.Value)
		if err != nil {
			// при сбое базы оставляем сообщение для повторной обработки
			if !errors.Is(err, models.ErrInvalidEvent) {
				return err
			}
			slog.Warn("skip invalid ticket event", "group", consumer.config.GroupID, "offset", message.Offset, "error", err)
		}
		if err := reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}
