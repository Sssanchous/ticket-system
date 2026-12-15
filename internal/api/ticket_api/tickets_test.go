package ticketapi

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticket-system/internal/models"
	pb "ticket-system/internal/pb/ticket_api"
	"ticket-system/internal/services/ticketservice"
)

// проверяем, что запрещённый переход даёт код Aborted
func TestForbiddenStatusTransitionReturnsConflict(test *testing.T) {
	if code := status.Code(ticketError(models.ErrTransition)); code != codes.Aborted {
		test.Fatalf("forbidden status transition returned %v", code)
	}
}

// проверяем, что обработчик отклоняет запрос без нового статуса
func TestChangeStatusRejectsMissingChange(test *testing.T) {
	handler := Tickets{}
	_, err := handler.ChangeStatus(test.Context(), &pb.ChangeStatusRequest{Id: 42})
	if status.Code(err) != codes.InvalidArgument {
		test.Fatalf("ChangeStatus without a change returned %v", err)
	}
}

// при сбое Redis возвращаем код Unavailable и скрываем детали подключения
func TestTicketErrorReportsUnavailableCache(test *testing.T) {
	err := errors.Join(ticketservice.ErrCache, errors.New("connection refused"))
	response := status.Convert(ticketError(err))
	if response.Code() != codes.Unavailable || response.Message() != ticketservice.ErrCache.Error() {
		test.Fatalf("cache error returned %v", response)
	}
}

// если время запроса истекло при работе с кешем, ожидаем код DeadlineExceeded
func TestTicketErrorPreservesRequestDeadline(test *testing.T) {
	err := errors.Join(ticketservice.ErrCache, context.DeadlineExceeded)
	if code := status.Code(ticketError(err)); code != codes.DeadlineExceeded {
		test.Fatalf("request deadline returned %v", code)
	}
}
