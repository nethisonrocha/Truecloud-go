package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/truecloud-challenge/orders/internal/entity"
)

func TestNewOrder(t *testing.T) {
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)

	// Valores em centavos: 10050 = 100.50.
	tests := []struct {
		name           string
		id             string
		customerName   string
		price          entity.Money
		tax            entity.Money
		wantFinalPrice string
		wantErr        error
	}{
		{
			name:           "pedido valido com calculo de final_price",
			id:             "order-1",
			customerName:   "Maria Silva",
			price:          10050,
			tax:            1235,
			wantFinalPrice: "112.85",
		},
		{
			name:         "falha quando id vazio",
			id:           "",
			customerName: "Maria Silva",
			price:        10000,
			tax:          1000,
			wantErr:      entity.ErrEmptyID,
		},
		{
			name:         "falha quando customer_name vazio",
			id:           "order-1",
			customerName: "   ",
			price:        10000,
			tax:          1000,
			wantErr:      entity.ErrEmptyCustomerName,
		},
		{
			name:         "falha quando price menor ou igual a zero",
			id:           "order-1",
			customerName: "Maria Silva",
			price:        0,
			tax:          1000,
			wantErr:      entity.ErrInvalidPrice,
		},
		{
			name:         "falha quando tax negativo",
			id:           "order-1",
			customerName: "Maria Silva",
			price:        10000,
			tax:          -1,
			wantErr:      entity.ErrInvalidTax,
		},
		{
			name:         "falha quando final_price excede NUMERIC(12,2)",
			id:           "order-1",
			customerName: "Maria Silva",
			price:        entity.MaxAmount,
			tax:          1,
			wantErr:      entity.ErrAmountTooLarge,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			order, err := entity.NewOrder(tc.id, tc.customerName, tc.price, tc.tax, now)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if order.FinalPrice.String() != tc.wantFinalPrice {
				t.Fatalf("expected final_price %s, got %s", tc.wantFinalPrice, order.FinalPrice)
			}
		})
	}
}
