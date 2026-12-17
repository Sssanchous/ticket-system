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

type HistoryEntry struct {
	ID        int64
	EventID   int64
	TicketID  int64
	OldStatus string
	NewStatus string
	CreatedAt time.Time
}
