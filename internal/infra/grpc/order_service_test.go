package grpcservice_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/truecloud-challenge/orders/internal/entity"
	grpcservice "github.com/truecloud-challenge/orders/internal/infra/grpc"
	"github.com/truecloud-challenge/orders/internal/infra/grpc/pb"
	"github.com/truecloud-challenge/orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubOrderLister struct {
	orders []entity.Order
	err    error
}

func (s *stubOrderLister) FindAll(_ context.Context) ([]entity.Order, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.orders, nil
}

func TestOrderService_ListOrders(t *testing.T) {
	t.Run("lista vazia", func(t *testing.T) {
		svc := grpcservice.NewOrderService(usecase.NewListOrdersUseCase(&stubOrderLister{}))
		resp, err := svc.ListOrders(context.Background(), &pb.Blank{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(resp.Orders) != 0 {
			t.Fatalf("expected 0 orders, got %d", len(resp.Orders))
		}
	})

	t.Run("dois pedidos distintos", func(t *testing.T) {
		now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
		o1, _ := entity.NewOrder("id-1", "Ana", 10000, 1000, now)
		o2, _ := entity.NewOrder("id-2", "Bruno", 20000, 2000, now)

		svc := grpcservice.NewOrderService(usecase.NewListOrdersUseCase(&stubOrderLister{
			orders: []entity.Order{o1, o2},
		}))
		resp, err := svc.ListOrders(context.Background(), &pb.Blank{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(resp.Orders) != 2 || resp.Orders[0].Id != "id-1" || resp.Orders[1].FinalPrice != "220.00" {
			t.Fatalf("unexpected grpc response: %+v", resp.Orders)
		}
	})

	t.Run("propaga erro como codes.Internal", func(t *testing.T) {
		svc := grpcservice.NewOrderService(usecase.NewListOrdersUseCase(&stubOrderLister{
			err: errors.New("db error"),
		}))
		_, err := svc.ListOrders(context.Background(), &pb.Blank{})
		if status.Code(err) != codes.Internal {
			t.Fatalf("expected codes.Internal, got %v", status.Code(err))
		}
	})
}
