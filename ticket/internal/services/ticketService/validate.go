package ticketService

import (
	"strings"
	"unicode/utf8"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

func validateTicketText(title, description string) error {
	// postgres не принимает нулевой байт в текстовых полях
	if strings.IndexByte(title, 0) >= 0 || strings.IndexByte(description, 0) >= 0 {
		return models.ErrInvalidText
	}
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return models.ErrInvalidTitle
	}
	return nil
}

func validateStatusChange(ticketID int64, status string) (string, error) {
	if err := validateTicketID(ticketID); err != nil {
		return "", err
	}
	// запрос со статусом new может только повторить текущий статус
	if status == models.StatusNew {
		return "", nil
	}
	previous, allowed := previousTicketStatus(status)
	if !allowed {
		return "", models.ErrInvalidStatus
	}
	return previous, nil
}

func previousTicketStatus(status string) (string, bool) {
	switch status {
	case models.StatusInProgress:
		return models.StatusNew, true
	case models.StatusClosed:
		return models.StatusInProgress, true
	default:
		return "", false
	}
}

func validateTicketID(id int64) error {
	if id <= 0 {
		return models.ErrInvalidID
	}
	return nil
}
