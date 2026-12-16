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
