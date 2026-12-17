package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidID    = errors.New("ticket id must be positive")
	ErrInvalidEvent = errors.New("invalid ticket event")
)

const (
	StatusNew        = "new"
	StatusInProgress = "in_progress"
	StatusClosed     = "closed"
)

type Notification struct {
	ID        int64
	EventID   int64
	TicketID  int64
	Message   string
	CreatedAt time.Time
}
