package models

import "testing"

// проверяем, из какого статуса разрешён переход и когда перехода нет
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

// проверяем текст уведомления о создании заявки
func TestCreatedTicketNotification(test *testing.T) {
	event := TicketEvent{TicketID: 42, Type: TicketCreated}
	if message := event.NotificationMessage(); message != "Заявка №42 создана" {
		test.Fatal(message)
	}
}

// проверяем, что уведомление содержит номер заявки, старый и новый статусы
func TestChangedStatusNotification(test *testing.T) {
	event := TicketEvent{TicketID: 42, Type: TicketStatusChanged, OldStatus: StatusInProgress, NewStatus: StatusClosed}
	if message := event.NotificationMessage(); message != "Статус заявки №42 изменён с in_progress на closed" {
		test.Fatal(message)
	}
}
