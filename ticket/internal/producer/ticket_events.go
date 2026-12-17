package producer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

type TicketOutbox interface {
	NextTicketEvent(ctx context.Context) (models.TicketEvent, bool, error)
	DeleteTicketEvent(ctx context.Context, eventID int64) error
}

type messageWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

type TicketProducer struct {
	writer *kafka.Writer
	outbox TicketOutbox
}

func NewTicketProducer(broker string, outbox TicketOutbox) *TicketProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        models.TicketEventsTopic,
		Balancer:     &kafka.Hash{},
		BatchSize:    1,
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  1,
		WriteTimeout: 3 * time.Second,
	}
	return &TicketProducer{writer: writer, outbox: outbox}
}

func (producer *TicketProducer) Publish(ctx context.Context) {
	defer producer.writer.Close()

	// отправляем события из outbox по одному
	for ctx.Err() == nil {
		publishContext, cancel := context.WithTimeout(ctx, 5*time.Second)
		published, err := publishNext(publishContext, producer.outbox, producer.writer)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("publish ticket event", "error", err)
		}
		if published {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func publishNext(ctx context.Context, outbox TicketOutbox, writer messageWriter) (bool, error) {
	event, found, err := outbox.NextTicketEvent(ctx)
	if err != nil || !found {
		return false, err
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return false, err
	}
	message := kafka.Message{
		Key:   []byte(strconv.FormatInt(event.TicketID, 10)),
		Value: eventJSON,
		Time:  event.CreatedAt,
	}

	if err := writer.WriteMessages(ctx, message); err != nil {
		return false, err
	}

	// удаляем запись только после подтверждения kafka
	if err := outbox.DeleteTicketEvent(ctx, event.ID); err != nil {
		return false, err
	}
	return true, nil
}
