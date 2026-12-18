package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/usecase"
)

type orderListerStub struct {
	orders []entity.Order
	err    error
}

func (s *orderListerStub) FindAll(_ context.Context) ([]entity.Order, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.orders, nil
}

func TestListOrdersUseCase_EmptyList(t *testing.T) {
	uc := usecase.NewListOrdersUseCase(&orderListerStub{
		orders: []entity.Order{},
	})

	result, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("expected nil error for empty repository, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil empty slice so JSON/protocols serialize as empty list")
	}
	if len(result) != 0 {
		t.Fatalf("expected 0 orders, got %d", len(result))
	}
}

func TestListOrdersUseCase_TwoDistinctOrders(t *testing.T) {
	t1 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 17, 11, 30, 0, 0, time.UTC)

	order1, err := entity.NewOrder("11111111-1111-4111-8111-111111111111", "Ana Souza", 15000, 1500, t1)
	if err != nil {
		t.Fatalf("failed to build order1: %v", err)
	}
	order2, err := entity.NewOrder("22222222-2222-4222-8222-222222222222", "Bruno Lima", 29990, 2010, t2)
	if err != nil {
		t.Fatalf("failed to build order2: %v", err)
	}

	uc := usecase.NewListOrdersUseCase(&orderListerStub{
		orders: []entity.Order{order1, order2},
	})

	result, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 orders, got %d", len(result))
	}

	if result[0].ID != order1.ID || result[0].CustomerName != "Ana Souza" || result[0].FinalPrice != "165.00" || result[0].CreatedAt != "2026-12-17T10:00:00Z" {
		t.Fatalf("unexpected first order: %+v", result[0])
	}
	if result[1].ID != order2.ID || result[1].CustomerName != "Bruno Lima" || result[1].FinalPrice != "320.00" || result[1].CreatedAt != "2026-12-17T11:30:00Z" {
		t.Fatalf("unexpected second order: %+v", result[1])
	}
}

func TestListOrdersUseCase_ReadFailureIsNotEmptyList(t *testing.T) {
	dbErr := errors.New("connection refused by database")
	uc := usecase.NewListOrdersUseCase(&orderListerStub{
		err: dbErr,
	})

	result, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error on repository read failure, got nil (must not silently return empty list)")
	}
	if !errors.Is(err, dbErr) {
		t.Fatalf("expected wrapped error %v, got %v", dbErr, err)
	}
	if result != nil {
		t.Fatalf("expected nil result on error, got %+v", result)
	}
}

// Contrasta, no mesmo teste, "consulta sem resultados" (sucesso com lista vazia)
// e "falha de acesso aos dados" (erro, sem lista).
func TestListOrdersUseCase_EmptyResultDiffersFromReadFailure(t *testing.T) {
	dbErr := errors.New("connection refused by database")

	empty, emptyErr := usecase.NewListOrdersUseCase(&orderListerStub{}).Execute(context.Background())
	failed, failedErr := usecase.NewListOrdersUseCase(&orderListerStub{err: dbErr}).Execute(context.Background())

	if emptyErr != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty query must succeed with an empty non-nil list, got result=%v err=%v", empty, emptyErr)
	}
	if failedErr == nil || failed != nil {
		t.Fatalf("read failure must return an error and no list, got result=%v err=%v", failed, failedErr)
	}
	if !errors.Is(failedErr, dbErr) {
		t.Fatalf("read failure must wrap the original cause, got %v", failedErr)
	}
}
