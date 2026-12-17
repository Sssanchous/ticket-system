package ticketeventconsumer

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Sssanchous/ticket-system/notification/internal/models"
	"github.com/Sssanchous/ticket-system/notification/internal/services/notificationService"
	"github.com/Sssanchous/ticket-system/notification/internal/services/processors/ticket_event_processor"
)

type serviceFunc func(context.Context, models.TicketEvent) error

func (handle serviceFunc) CreateNotification(ctx context.Context, event models.TicketEvent) error {
	return handle(ctx, event)
}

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

// при сбое подтверждения следующее сообщение должно остаться непрочитанным
func TestCommitFailureStopsBeforeNextEvent(t *testing.T) {
	reader := &readerStub{
		messages:  []kafka.Message{{Offset: 4, Value: []byte(created)}, {Offset: 5, Value: []byte(created)}},
		commitErr: errors.New("commit failed"),
	}
	handled := 0
	service := serviceFunc(func(context.Context, models.TicketEvent) error {
		handled++
		return nil
	})
	consumer := NewTicketConsumer("kafka:9094", "notification", ticketeventprocessor.NewTicketEventProcessor(service))
	err := consumer.readTicketEvents(t.Context(), reader)
	if !errors.Is(err, reader.commitErr) || handled != 1 || len(reader.messages) != 1 || len(reader.committed) != 0 {
		t.Fatalf("handled=%d remaining=%d error=%v", handled, len(reader.messages), err)
	}
}

const created = `{"event_id":7,"ticket_id":42,"type":"ticket.created","new_status":"new","created_at":"2026-01-01T10:00:00Z"}`

func TestCommitAfterHandling(t *testing.T) {
	reader := &readerStub{messages: []kafka.Message{{Offset: 5, Value: []byte(created)}}}
	var received models.TicketEvent
	service := serviceFunc(func(_ context.Context, event models.TicketEvent) error {
		if len(reader.committed) != 0 {
			t.Fatal("offset committed before handling")
		}
		received = event
		return nil
	})
	consumer := NewTicketConsumer("kafka:9094", "notification", ticketeventprocessor.NewTicketEventProcessor(service))
	err := consumer.readTicketEvents(t.Context(), reader)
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
	service := serviceFunc(func(context.Context, models.TicketEvent) error {
		return failure
	})
	consumer := NewTicketConsumer("kafka:9094", "notification", ticketeventprocessor.NewTicketEventProcessor(service))
	err := consumer.readTicketEvents(t.Context(), reader)
	if !errors.Is(err, failure) || len(reader.committed) != 1 || reader.committed[0] != 4 {
		t.Fatalf("offsets=%v error=%v", reader.committed, err)
	}
}

func TestInvalidEventDoesNotBlockNextMessage(t *testing.T) {
	invalid := strings.Replace(created, `"new_status":"new"`, `"new_status":"closed"`, 1)
	reader := &readerStub{messages: []kafka.Message{
		{Offset: 4, Value: []byte(invalid)},
		{Offset: 5, Value: []byte(created)},
	}}
	var statuses []string
	service := serviceFunc(func(_ context.Context, event models.TicketEvent) error {
		if err := notificationService.ValidateEvent(event); err != nil {
			return err
		}
		statuses = append(statuses, event.NewStatus)
		return nil
	})
	consumer := NewTicketConsumer("kafka:9094", "notification", ticketeventprocessor.NewTicketEventProcessor(service))
	err := consumer.readTicketEvents(t.Context(), reader)
	if !errors.Is(err, io.EOF) || !slices.Equal(reader.committed, []int64{4, 5}) || !slices.Equal(statuses, []string{models.StatusNew}) {
		t.Fatalf("offsets=%v statuses=%v error=%v", reader.committed, statuses, err)
	}
}

type eventRecorder struct {
	event models.TicketEvent
	err   error
}

func (service *eventRecorder) CreateNotification(_ context.Context, event models.TicketEvent) error {
	service.event = event
	return service.err
}

func TestHandleForwardsEventAndReturnsServiceError(t *testing.T) {
	service := &eventRecorder{err: errors.New("storage unavailable")}
	processor := ticketeventprocessor.NewTicketEventProcessor(service)
	message := []byte(`{"event_id":9,"ticket_id":42,"type":"ticket.status_changed","old_status":"new","new_status":"in_progress","created_at":"2026-01-01T10:00:00Z"}`)
	err := processor.Handle(t.Context(), message)
	want := models.TicketEvent{
		ID: 9, TicketID: 42, Type: models.TicketStatusChanged,
		OldStatus: models.StatusNew, NewStatus: models.StatusInProgress,
		CreatedAt: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	if !errors.Is(err, service.err) || service.event != want {
		t.Fatalf("event=%+v error=%v", service.event, err)
	}
}

func TestHandleRejectsMalformedMessageBeforeCallingService(t *testing.T) {
	processor := ticketeventprocessor.NewTicketEventProcessor(nil)
	for _, data := range []string{"{", `{"ticket_id":"abc"}`, `{"created_at":"yesterday"}`} {
		if err := processor.Handle(t.Context(), []byte(data)); !errors.Is(err, models.ErrInvalidEvent) {
			t.Errorf("message=%s error=%v", data, err)
		}
	}
}
