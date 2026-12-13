package models

import "testing"

func TestPreviousTicketStatus(test *testing.T) {
	for _, transition := range []struct {
		status   string
		previous string
		allowed  bool
	}{
		{StatusNew, "", false},
		{StatusInProgress, StatusNew, true},
		{StatusClosed, StatusInProgress, true},
		{"unknown", "", false},
	} {
		previous, allowed := PreviousTicketStatus(transition.status)
		if previous != transition.previous || allowed != transition.allowed {
			test.Errorf("PreviousTicketStatus(%q) = %q, %t", transition.status, previous, allowed)
		}
	}
}

func TestCreatedTicketNotification(test *testing.T) {
	event := TicketEvent{TicketID: 42, Type: TicketCreated}
	if message := event.NotificationMessage(); message != "Заявка №42 создана" {
		test.Fatal(message)
	}
}

func TestChangedStatusNotification(test *testing.T) {
	event := TicketEvent{TicketID: 42, Type: TicketStatusChanged, OldStatus: StatusInProgress, NewStatus: StatusClosed}
	if message := event.NotificationMessage(); message != "Статус заявки №42 изменён с in_progress на closed" {
		test.Fatal(message)
	}
}
