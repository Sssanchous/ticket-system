package producer

import (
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
}

func (o *outboxStub) NextTicketEvent(context.Context) (models.TicketEvent, bool, error) {
	return o.event, o.event.ID != 0, nil
}

func (o *outboxStub) DeleteTicketEvent(_ context.Context, eventID int64) error {
	o.deletedID = eventID
	return nil
}

type writerStub struct {
	messages []kafka.Message
	err      error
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
