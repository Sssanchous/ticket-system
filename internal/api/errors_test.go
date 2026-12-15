package api

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	"ticket-system/internal/services/ticketservice"
)

// проверяем, что запрещённый переход даёт код Aborted
func TestForbiddenStatusTransitionReturnsConflict(test *testing.T) {
	if code := status.Code(Error(models.ErrTransition)); code != codes.Aborted {
		test.Fatalf("forbidden status transition returned %v", code)
	}
}

// при сбое Redis возвращаем код Unavailable и скрываем детали подключения
func TestTicketErrorReportsUnavailableCache(test *testing.T) {
	err := errors.Join(ticketservice.ErrCache, errors.New("connection refused"))
	response := status.Convert(Error(err))
	if response.Code() != codes.Unavailable || response.Message() != ticketservice.ErrCache.Error() {
		test.Fatalf("cache error returned %v", response)
	}
}

// если время запроса истекло при работе с кешем, ожидаем код DeadlineExceeded
func TestTicketErrorPreservesRequestDeadline(test *testing.T) {
	err := errors.Join(ticketservice.ErrCache, context.DeadlineExceeded)
	if code := status.Code(Error(err)); code != codes.DeadlineExceeded {
		test.Fatalf("request deadline returned %v", code)
	}
}
