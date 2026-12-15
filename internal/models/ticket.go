package models

import (
	"errors"
	"fmt"
	"time"
)

// общие ошибки проверки ID, поиска заявки и смены статуса
var (
	ErrInvalidID  = errors.New("ticket id must be positive")
	ErrNotFound   = errors.New("ticket not found")
	ErrTransition = errors.New("allowed transitions: new -> in_progress -> closed")
)

// статусы заявок, типы событий и название топика Kafka
const (
	StatusNew        = "new"
	StatusInProgress = "in_progress"
	StatusClosed     = "closed"

	TicketCreated       = "ticket.created"
	TicketStatusChanged = "ticket.status_changed"
	TicketEventsTopic   = "ticket.events"
)

// данные заявки
type Ticket struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// определяем, из какого статуса разрешён переход
func PreviousTicketStatus(status string) (string, bool) {
	switch status {
	case StatusInProgress:
		return StatusNew, true
	case StatusClosed:
		return StatusInProgress, true
	default:
		return "", false
	}
}

// событие о создании заявки или смене статуса
type TicketEvent struct {
	ID        int64     `json:"event_id"`
	TicketID  int64     `json:"ticket_id"`
	Type      string    `json:"type"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	CreatedAt time.Time `json:"created_at"`
}

// составляем текст уведомления по событию
func (event TicketEvent) NotificationMessage() string {
	if event.Type == TicketCreated {
		return fmt.Sprintf("Заявка №%d создана", event.TicketID)
	}
	return fmt.Sprintf("Статус заявки №%d изменён с %s на %s", event.TicketID, event.OldStatus, event.NewStatus)
}

// одна запись в истории заявки
type HistoryEntry struct {
	ID        int64
	EventID   int64
	TicketID  int64
	OldStatus string
	NewStatus string
	CreatedAt time.Time
}

// уведомление о событии по заявке
type Notification struct {
	ID        int64
	EventID   int64
	TicketID  int64
	Message   string
	CreatedAt time.Time
}
