package consumer

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/segmentio/kafka-go"

	"ticket-system/internal/models"
)

// имитируем один пакет Kafka и отмечаем, какую позицию подтвердил консюмер
type readerStub struct {
	messages  []kafka.Message
	committed []int64
}

func (r *readerStub) FetchMessage(context.Context) (kafka.Message, error) {
	if len(r.messages) == 0 {
		return kafka.Message{}, io.EOF
	}
	message := r.messages[0]
	r.messages = r.messages[1:]
	return message, nil
}

func (r *readerStub) CommitMessages(_ context.Context, messages ...kafka.Message) error {
	for _, message := range messages {
		r.committed = append(r.committed, message.Offset)
	}
	return nil
}

const created = `{"event_id":7,"ticket_id":42,"type":"ticket.created","new_status":"new","created_at":"2026-01-01T10:00:00Z"}`

// подтверждаем сообщение только после успешной обработки сервисом
func TestCommitAfterHandling(t *testing.T) {
	reader := &readerStub{messages: []kafka.Message{{Offset: 5, Value: []byte(created)}}}
	var received models.TicketEvent
	err := readTicketEvents(t.Context(), reader, "history", func(_ context.Context, event models.TicketEvent) error {
		if len(reader.committed) != 0 {
			t.Fatal("offset committed before handling")
		}
		received = event
		return nil
	})
	if !errors.Is(err, io.EOF) || received.ID != 7 || received.TicketID != 42 || len(reader.committed) != 1 || reader.committed[0] != 5 {
		t.Fatalf("event=%+v offsets=%v error=%v", received, reader.committed, err)
	}
}

// пропускаем повреждённое сообщение, но при сбое базы не подтверждаем следующее
func TestSkipInvalidAndRetryStorageFailure(t *testing.T) {
	reader := &readerStub{messages: []kafka.Message{
		{Offset: 4, Value: []byte("{")},
		{Offset: 5, Value: []byte(created)},
	}}
	failure := errors.New("database offline")
	err := readTicketEvents(t.Context(), reader, "notification", func(context.Context, models.TicketEvent) error {
		return failure
	})
	if !errors.Is(err, failure) || len(reader.committed) != 1 || reader.committed[0] != 4 {
		t.Fatalf("offsets=%v error=%v", reader.committed, err)
	}
}
