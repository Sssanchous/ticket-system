package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"ticket-system/internal/models"
)

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

// настраиваем чтение событий из Kafka для группы history или notification
func ConsumeTickets(ctx context.Context, broker, group string, handleEvent func(context.Context, models.TicketEvent) error) {
	readerConfig := kafka.ReaderConfig{
		Brokers:     []string{broker},
		GroupID:     group,
		Topic:       models.TicketEventsTopic,
		StartOffset: kafka.FirstOffset,
		MaxWait:     time.Second,
	}

	// после сбоя через секунду возобновляем чтение с последней подтверждённой позиции
	for ctx.Err() == nil {
		reader := kafka.NewReader(readerConfig)
		err := readTicketEvents(ctx, reader, group, handleEvent)
		_ = reader.Close()
		if ctx.Err() != nil {
			return
		}
		slog.Warn("retry ticket consumer", "group", group, "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// читаем сообщения по одному и передаём события сервису истории или уведомлений
func readTicketEvents(ctx context.Context, reader messageReader, group string, handleEvent func(context.Context, models.TicketEvent) error) error {
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		// некорректное сообщение пропускаем, а при ошибке сохранения выходим без подтверждения
		event, err := decodeTicketEvent(message.Value)
		if err == nil {
			err = handleEvent(ctx, event)
			if err != nil && !errors.Is(err, models.ErrInvalidEvent) {
				return fmt.Errorf("save ticket event %d: %w", event.ID, err)
			}
		}
		if err != nil {
			slog.Warn("skip invalid ticket event", "group", group, "offset", message.Offset, "error", err)
		}

		// сообщаем Kafka, с какой позиции группе продолжать чтение
		if err := reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

// преобразуем JSON в TicketEvent и проверяем обязательные поля
func decodeTicketEvent(payload []byte) (models.TicketEvent, error) {
	var event models.TicketEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return event, err
	}
	if event.ID <= 0 || event.TicketID <= 0 || event.CreatedAt.IsZero() || event.NewStatus == "" {
		return event, errors.New("incomplete ticket event")
	}

	// принимаем только события создания заявки и смены статуса
	switch event.Type {
	case models.TicketCreated, models.TicketStatusChanged:
		return event, nil
	default:
		return event, fmt.Errorf("unknown event type %q", event.Type)
	}
}
