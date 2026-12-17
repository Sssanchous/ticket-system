package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidText   = errors.New("title and description cannot contain a null character")
	ErrInvalidTitle  = errors.New("title must contain 1 to 200 characters")
	ErrInvalidStatus = errors.New("status must be new, in_progress or closed")
	ErrInvalidID     = errors.New("ticket id must be positive")
	ErrNotFound      = errors.New("ticket not found")
	ErrTransition    = errors.New("allowed transitions: new -> in_progress -> closed")
)

const (
	StatusNew        = "new"
	StatusInProgress = "in_progress"
	StatusClosed     = "closed"
)

type Ticket struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type HistoryEntry struct {
	ID        int64
	EventID   int64
	TicketID  int64
	OldStatus string
	NewStatus string
	CreatedAt *time.Time
}

type Notification struct {
	ID        int64
	EventID   int64
	TicketID  int64
	Message   string
	CreatedAt *time.Time
}
