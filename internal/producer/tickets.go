package producer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	"ticket-system/internal/models"
)

// методы для чтения и удаления событий из очереди PostgreSQL
type TicketOutbox interface {
	NextTicketEvent(ctx context.Context) (models.TicketEvent, bool, error)
	DeleteTicketEvent(ctx context.Context, eventID int64) error
}

type messageWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

// настраиваем отправку событий в Kafka по одному с подтверждением
func PublishTickets(ctx context.Context, broker string, outbox TicketOutbox) {
	writer := kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        models.TicketEventsTopic,
		Balancer:     &kafka.Hash{},
		BatchSize:    1,
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  1,
		WriteTimeout: 3 * time.Second,
	}
	defer writer.Close()

	// пока сервис работает, даём до 5 секунд на обработку каждого события
	for ctx.Err() == nil {
		publishContext, cancel := context.WithTimeout(ctx, 5*time.Second)
		published, err := publishNext(publishContext, outbox, &writer)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("publish ticket event", "error", err)
		}
		if published {
			continue
		}

		// если очередь пуста или произошла ошибка, ждём полсекунды перед повторной проверкой
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// берём следующее событие из таблицы ticket_outbox
func publishNext(ctx context.Context, outbox TicketOutbox, writer messageWriter) (bool, error) {
	event, found, err := outbox.NextTicketEvent(ctx)
	if err != nil || !found {
		return false, err
	}

	// записываем событие в JSON и используем ID заявки как ключ сообщения
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return false, err
	}
	message := kafka.Message{
		Key:   []byte(strconv.FormatInt(event.TicketID, 10)),
		Value: eventJSON,
		Time:  event.CreatedAt,
	}

	// отправляем сообщение в Kafka, при ошибке оставляем событие в очереди
	if err := writer.WriteMessages(ctx, message); err != nil {
		return false, err
	}

	// только после подтверждения Kafka удаляем событие из очереди по его ID
	if err := outbox.DeleteTicketEvent(ctx, event.ID); err != nil {
		return false, err
	}
	return true, nil
}
