package entity_test

import (
	"errors"
	"testing"

	"github.com/truecloud-challenge/orders/internal/entity"
)

func TestParseMoney(t *testing.T) {
	tests := []struct {
		in      string
		want    entity.Money
		wantErr error
	}{
		{in: "150", want: 15000},
		{in: "150.5", want: 15050},
		{in: "150.50", want: 15050},
		{in: "299.90", want: 29990},
		{in: "0.10", want: 10},
		{in: " 20.10 ", want: 2010},
		{in: "-1.50", want: -150},
		{in: "9999999999.99", want: entity.MaxAmount},
		// Com float64, 1.005 vira 1.00499999... e seria arredondado para 1.00.
		// Aqui o valor é rejeitado em vez de arredondado silenciosamente.
		{in: "1.005", wantErr: entity.ErrInvalidAmount},
		{in: "", wantErr: entity.ErrInvalidAmount},
		{in: "abc", wantErr: entity.ErrInvalidAmount},
		{in: "150.", wantErr: entity.ErrInvalidAmount},
		{in: ".50", wantErr: entity.ErrInvalidAmount},
		{in: "1e2", wantErr: entity.ErrInvalidAmount},
		{in: "1,50", wantErr: entity.ErrInvalidAmount},
		{in: "1234567890123456", wantErr: entity.ErrInvalidAmount},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := entity.ParseMoney(tc.in)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got value=%d err=%v", tc.wantErr, got, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("expected %d cents, got %d", tc.want, got)
			}
		})
	}
}

func TestMoneyString(t *testing.T) {
	tests := map[entity.Money]string{
		0:     "0.00",
		5:     "0.05",
		10:    "0.10",
		15000: "150.00",
		29990: "299.90",
		-150:  "-1.50",
	}
	for cents, want := range tests {
		if got := cents.String(); got != want {
			t.Fatalf("Money(%d).String() = %q, want %q", cents, got, want)
		}
	}
}

// Somar dez vezes 0.10 em float64 dá 0.9999999999999999; em centavos dá exatamente 1.00.
func TestMoneySumIsExact(t *testing.T) {
	ten, err := entity.ParseMoney("0.10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var total entity.Money
	for i := 0; i < 10; i++ {
		total += ten
	}
	if total.String() != "1.00" {
		t.Fatalf("expected 1.00, got %s", total)
	}
}
