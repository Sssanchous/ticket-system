package ticketapi

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "ticket-system/internal/pb/ticket_api"
)

// проверяем, что обработчик отклоняет запрос без нового статуса
func TestChangeStatusRejectsMissingChange(test *testing.T) {
	handler := Tickets{}
	_, err := handler.ChangeStatus(test.Context(), &pb.ChangeStatusRequest{Id: 42})
	if status.Code(err) != codes.InvalidArgument {
		test.Fatalf("ChangeStatus without a change returned %v", err)
	}
}
