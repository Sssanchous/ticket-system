package consumer

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/segmentio/kafka-go"

	"ticket-system/internal/models"
	"ticket-system/internal/services/historyservice"
)

// имитируем один пакет Kafka и отмечаем, какую позицию подтвердил консюмер
type readerStub struct {
	messages  []kafka.Message
	committed []int64
	commitErr error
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
	if r.commitErr != nil {
		return r.commitErr
	}
	for _, message := range messages {
		r.committed = append(r.committed, message.Offset)
	}
	return nil
}

// Сбой подтверждения после сохранения события должен остановить чтение до следующего сообщения.
func TestCommitFailureStopsBeforeNextEvent(t *testing.T) {
	reader := &readerStub{
		messages:  []kafka.Message{{Offset: 4, Value: []byte(created)}, {Offset: 5, Value: []byte(created)}},
		commitErr: errors.New("commit failed"),
	}
	handled := 0
	err := readTicketEvents(t.Context(), reader, "history", func(context.Context, models.TicketEvent) error {
		handled++
		return nil
	})
	if !errors.Is(err, reader.commitErr) || handled != 1 || len(reader.messages) != 1 || len(reader.committed) != 0 {
		t.Fatalf("handled=%d remaining=%d error=%v", handled, len(reader.messages), err)
	}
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

func TestInvalidHistoryEventDoesNotBlockNextMessage(t *testing.T) {
	invalid := strings.Replace(created, `"new_status":"new"`, `"new_status":"closed"`, 1)
	reader := &readerStub{messages: []kafka.Message{
		{Offset: 4, Value: []byte(invalid)},
		{Offset: 5, Value: []byte(created)},
	}}
	storage := &historyRecorder{}
	err := readTicketEvents(t.Context(), reader, "history", historyservice.New(storage).HandleTicketEvent)
	if !errors.Is(err, io.EOF) || !slices.Equal(reader.committed, []int64{4, 5}) || !slices.Equal(storage.statuses, []string{models.StatusNew}) {
		t.Fatalf("offsets=%v statuses=%v error=%v", reader.committed, storage.statuses, err)
	}
}

type historyRecorder struct {
	statuses []string
}

func (storage *historyRecorder) SaveHistoryEntry(_ context.Context, entry models.HistoryEntry) error {
	storage.statuses = append(storage.statuses, entry.NewStatus)
	return nil
}

func (*historyRecorder) ListTicketHistory(context.Context, int64) ([]models.HistoryEntry, error) {
	return nil, nil
}
