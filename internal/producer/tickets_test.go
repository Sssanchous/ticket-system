package producer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"ticket-system/internal/models"
)

type outboxStub struct {
	event     models.TicketEvent
	deletedID int64
	deleteErr error
}

func (o *outboxStub) NextTicketEvent(context.Context) (models.TicketEvent, bool, error) {
	return o.event, o.event.ID != 0, nil
}

func (o *outboxStub) DeleteTicketEvent(_ context.Context, eventID int64) error {
	if o.deleteErr != nil {
		return o.deleteErr
	}
	o.deletedID = eventID
	o.event = models.TicketEvent{}
	return nil
}

type writerStub struct {
	messages []kafka.Message
	err      error
}

// Пустая очередь не требует обращения к Kafka. Проверяем остановку по отмене контекста.
func TestPublishTicketsStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	outbox := &emptyOutbox{cancel: cancel}
	PublishTickets(ctx, "kafka:9094", outbox)
	if ctx.Err() != context.Canceled || outbox.reads != 1 {
		t.Fatalf("unexpected shutdown: reads=%d error=%v", outbox.reads, ctx.Err())
	}
}

type emptyOutbox struct {
	outboxStub
	cancel context.CancelFunc
	reads  int
}

func (o *emptyOutbox) NextTicketEvent(context.Context) (models.TicketEvent, bool, error) {
	o.reads++
	o.cancel()
	return models.TicketEvent{}, false, nil
}

func (w *writerStub) WriteMessages(_ context.Context, messages ...kafka.Message) error {
	w.messages = append(w.messages, messages...)
	return w.err
}

// проверяем ключ заявки, тело сообщения и удаление по ID события
func TestPublishNextSendsEventAndDeletesByEventID(t *testing.T) {
	event := models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: "new", CreatedAt: time.Now().UTC()}
	outbox := &outboxStub{event: event}
	writer := &writerStub{}
	ok, err := publishNext(t.Context(), outbox, writer)
	if !ok || err != nil || len(writer.messages) != 1 || outbox.deletedID != 7 {
		t.Fatalf("published=%t deleted=%d error=%v", ok, outbox.deletedID, err)
	}
	message := writer.messages[0]
	var received models.TicketEvent
	if err := json.Unmarshal(message.Value, &received); err != nil || received != event || string(message.Key) != "42" {
		t.Fatalf("key=%s event=%+v error=%v", message.Key, received, err)
	}
}

// если Kafka не подтвердила запись, событие остаётся в outbox
func TestPublishNextKeepsEventOnFailure(t *testing.T) {
	outbox := &outboxStub{event: models.TicketEvent{ID: 7, TicketID: 42}}
	writer := &writerStub{err: errors.New("Kafka unavailable")}
	ok, err := publishNext(t.Context(), outbox, writer)
	if ok || !errors.Is(err, writer.err) || outbox.deletedID != 0 {
		t.Fatalf("published=%t deleted=%d error=%v", ok, outbox.deletedID, err)
	}
}

// Если Kafka уже приняла сообщение, а удаление из outbox не удалось,
// повторяем отправку с тем же event_id. Он нужен для защиты от дублей.
func TestPublishNextRetriesAfterDeleteFailure(t *testing.T) {
	outbox := &outboxStub{
		event:     models.TicketEvent{ID: 7, TicketID: 42, Type: models.TicketCreated, NewStatus: "new", CreatedAt: time.Now()},
		deleteErr: errors.New("delete failed"),
	}
	writer := &writerStub{}
	ok, err := publishNext(t.Context(), outbox, writer)
	if ok || !errors.Is(err, outbox.deleteErr) || len(writer.messages) != 1 {
		t.Fatalf("first attempt: published=%t error=%v", ok, err)
	}

	outbox.deleteErr = nil
	ok, err = publishNext(t.Context(), outbox, writer)
	if !ok || err != nil || outbox.deletedID != 7 || len(writer.messages) != 2 {
		t.Fatalf("retry: published=%t deleted=%d error=%v", ok, outbox.deletedID, err)
	}
	if !bytes.Equal(writer.messages[0].Value, writer.messages[1].Value) {
		t.Fatal("event changed between attempts")
	}
	ok, err = publishNext(t.Context(), outbox, writer)
	if ok || err != nil || len(writer.messages) != 2 {
		t.Fatal("empty outbox must not publish messages")
	}
}
