package api

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
)

// проверяем, что запрещённый переход даёт код Aborted
func TestForbiddenStatusTransitionReturnsConflict(test *testing.T) {
	if code := status.Code(Error(models.ErrTransition)); code != codes.Aborted {
		test.Fatalf("forbidden status transition returned %v", code)
	}
}

// если время запроса истекло при обращении к хранилищу, ожидаем код DeadlineExceeded
func TestTicketErrorPreservesRequestDeadline(test *testing.T) {
	if code := status.Code(Error(context.DeadlineExceeded)); code != codes.DeadlineExceeded {
		test.Fatalf("request deadline returned %v", code)
	}
}
