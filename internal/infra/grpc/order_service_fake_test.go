package grpcservice_test

import (
	"context"
	"errors"
	"testing"

	grpcservice "github.com/truecloud-challenge/orders/internal/infra/grpc"
	"github.com/truecloud-challenge/orders/internal/infra/grpc/pb"
	"github.com/truecloud-challenge/orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeListExecutor struct {
	out []usecase.OrderOutputDTO
	err error
}

func (f fakeListExecutor) Execute(context.Context) ([]usecase.OrderOutputDTO, error) {
	return f.out, f.err
}

// O adaptador depende apenas da interface ListOrdersExecutor: aqui nao ha caso de uso nem repositorio.
func TestOrderService_ListOrders_WithFakeExecutor(t *testing.T) {
	svc := grpcservice.NewOrderService(fakeListExecutor{out: []usecase.OrderOutputDTO{
		{ID: "id-1", CustomerName: "Ana", Price: "10.00", Tax: "1.00", FinalPrice: "11.00", CreatedAt: "2026-01-01T00:00:00Z"},
	}})

	resp, err := svc.ListOrders(context.Background(), &pb.Blank{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Orders) != 1 || resp.Orders[0].Id != "id-1" || resp.Orders[0].FinalPrice != "11.00" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestOrderService_ListOrders_ExecutorErrorMapsToInternal(t *testing.T) {
	svc := grpcservice.NewOrderService(fakeListExecutor{err: errors.New("boom")})

	resp, err := svc.ListOrders(context.Background(), &pb.Blank{})
	if resp != nil || status.Code(err) != codes.Internal {
		t.Fatalf("expected nil response and codes.Internal, got resp=%v err=%v", resp, err)
	}
}
