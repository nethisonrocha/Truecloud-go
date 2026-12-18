package graph_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/infra/graphql/graph"
	"github.com/truecloud-challenge/orders/internal/usecase"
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

func TestGraphQLResolver_ListOrders(t *testing.T) {
	t.Run("lista vazia", func(t *testing.T) {
		r := graph.NewResolver(usecase.NewListOrdersUseCase(&stubOrderLister{}))
		orders, err := r.Query().ListOrders(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if orders == nil || len(orders) != 0 {
			t.Fatalf("expected empty non-nil slice, got %+v", orders)
		}
	})

	t.Run("dois pedidos distintos", func(t *testing.T) {
		now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
		o1, _ := entity.NewOrder("id-1", "Ana", 10000, 1000, now)
		o2, _ := entity.NewOrder("id-2", "Bruno", 20000, 2000, now)

		r := graph.NewResolver(usecase.NewListOrdersUseCase(&stubOrderLister{
			orders: []entity.Order{o1, o2},
		}))
		orders, err := r.Query().ListOrders(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(orders) != 2 || orders[0].ID != "id-1" || orders[1].FinalPrice != "220.00" {
			t.Fatalf("unexpected graphql response: %+v", orders)
		}
	})

	t.Run("propaga erro de leitura", func(t *testing.T) {
		r := graph.NewResolver(usecase.NewListOrdersUseCase(&stubOrderLister{
			err: errors.New("db error"),
		}))
		_, err := r.Query().ListOrders(context.Background())
		if err == nil {
			t.Fatal("expected graphql error on db read failure")
		}
	})
}
