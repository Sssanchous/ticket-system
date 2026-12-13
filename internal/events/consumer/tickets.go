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

func ConsumeTickets(ctx context.Context, broker, group string, saveEvent func(context.Context, models.TicketEvent) error) {
	readerConfig := kafka.ReaderConfig{
		Brokers:     []string{broker},
		GroupID:     group,
		Topic:       models.TicketEventsTopic,
		StartOffset: kafka.FirstOffset,
		MaxWait:     time.Second,
	}
	for ctx.Err() == nil {
		err := readTicketEvents(ctx, readerConfig, saveEvent)
		if ctx.Err() != nil {
			return
		}
		// После сбоя группа продолжит с последней подтверждённой позиции.
		slog.Warn("retry ticket consumer", "group", group, "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func readTicketEvents(ctx context.Context, readerConfig kafka.ReaderConfig, saveEvent func(context.Context, models.TicketEvent) error) error {
	reader := kafka.NewReader(readerConfig)
	defer reader.Close()

	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		event, err := decodeTicketEvent(message.Value)
		if err != nil {
			slog.Warn("skip invalid ticket event", "group", readerConfig.GroupID, "offset", message.Offset, "error", err)
		} else if err := saveEvent(ctx, event); err != nil {
			return fmt.Errorf("save ticket event %d: %w", event.ID, err)
		}
		if err := reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

func decodeTicketEvent(payload []byte) (models.TicketEvent, error) {
	var event models.TicketEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return event, err
	}
	if event.ID <= 0 || event.TicketID <= 0 || event.CreatedAt.IsZero() || event.NewStatus == "" {
		return event, errors.New("incomplete ticket event")
	}
	switch event.Type {
	case models.TicketCreated, models.TicketStatusChanged:
		return event, nil
	default:
		return event, fmt.Errorf("unknown event type %q", event.Type)
	}
}
