package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/usecase"
)

// orderCreatorStub implementa usecase.OrderCreator em memória e registra o que foi salvo.
type orderCreatorStub struct {
	saved []entity.Order
	err   error
}

func (s *orderCreatorStub) Save(_ context.Context, order entity.Order) error {
	if s.err != nil {
		return s.err
	}
	s.saved = append(s.saved, order)
	return nil
}

func TestCreateOrderUseCase_Success(t *testing.T) {
	repo := &orderCreatorStub{}
	uc := usecase.NewCreateOrderUseCase(repo)

	out, err := uc.Execute(context.Background(), usecase.CreateOrderInputDTO{
		CustomerName: "  Ana Souza  ",
		Price:        "150",
		Tax:          "15.5",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := uuid.Parse(out.ID); err != nil {
		t.Fatalf("expected a UUID as id, got %q", out.ID)
	}
	if out.CustomerName != "Ana Souza" || out.Price != "150.00" || out.Tax != "15.50" || out.FinalPrice != "165.50" {
		t.Fatalf("unexpected output: %+v", out)
	}
	if out.CreatedAt == "" {
		t.Fatal("expected created_at to be set")
	}

	// O que foi persistido é o mesmo pedido devolvido ao adaptador.
	if len(repo.saved) != 1 {
		t.Fatalf("expected 1 saved order, got %d", len(repo.saved))
	}
	saved := repo.saved[0]
	if saved.ID != out.ID || saved.Price != 15000 || saved.Tax != 1550 || saved.FinalPrice != 16550 {
		t.Fatalf("saved order differs from output: saved=%+v out=%+v", saved, out)
	}
}

func TestCreateOrderUseCase_TwoOrdersGetDistinctIDs(t *testing.T) {
	repo := &orderCreatorStub{}
	uc := usecase.NewCreateOrderUseCase(repo)
	input := usecase.CreateOrderInputDTO{CustomerName: "Ana Souza", Price: "150.00", Tax: "15.00"}

	first, err1 := uc.Execute(context.Background(), input)
	second, err2 := uc.Execute(context.Background(), input)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v, %v", err1, err2)
	}
	if first.ID == second.ID {
		t.Fatalf("expected distinct ids for identical input, got %s twice", first.ID)
	}
}

// Entradas inválidas são rejeitadas antes de chegar ao repositório.
func TestCreateOrderUseCase_InvalidInputIsNotSaved(t *testing.T) {
	tests := []struct {
		name    string
		input   usecase.CreateOrderInputDTO
		wantErr error
	}{
		{"price com mais de 2 casas", usecase.CreateOrderInputDTO{CustomerName: "Ana", Price: "1.005", Tax: "0"}, entity.ErrInvalidAmount},
		{"tax nao numerico", usecase.CreateOrderInputDTO{CustomerName: "Ana", Price: "10", Tax: "abc"}, entity.ErrInvalidAmount},
		{"price ausente", usecase.CreateOrderInputDTO{CustomerName: "Ana", Tax: "1"}, entity.ErrInvalidAmount},
		{"price zero", usecase.CreateOrderInputDTO{CustomerName: "Ana", Price: "0", Tax: "1"}, entity.ErrInvalidPrice},
		{"tax negativo", usecase.CreateOrderInputDTO{CustomerName: "Ana", Price: "10", Tax: "-1"}, entity.ErrInvalidTax},
		{"nome vazio", usecase.CreateOrderInputDTO{CustomerName: "   ", Price: "10", Tax: "1"}, entity.ErrEmptyCustomerName},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &orderCreatorStub{}
			_, err := usecase.NewCreateOrderUseCase(repo).Execute(context.Background(), tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
			if len(repo.saved) != 0 {
				t.Fatalf("invalid input must not be saved, got %d saved", len(repo.saved))
			}
		})
	}
}

// Uma falha ao gravar é propagada com a causa original e não se confunde com erro de validação.
func TestCreateOrderUseCase_SaveFailureIsPropagated(t *testing.T) {
	dbErr := errors.New("connection refused by database")
	uc := usecase.NewCreateOrderUseCase(&orderCreatorStub{err: dbErr})

	out, err := uc.Execute(context.Background(), usecase.CreateOrderInputDTO{CustomerName: "Ana", Price: "10.00", Tax: "1.00"})
	if !errors.Is(err, dbErr) {
		t.Fatalf("expected wrapped %v, got %v", dbErr, err)
	}
	if out != (usecase.OrderOutputDTO{}) {
		t.Fatalf("expected empty output on failure, got %+v", out)
	}
	for _, validation := range []error{entity.ErrInvalidAmount, entity.ErrInvalidPrice, entity.ErrInvalidTax, entity.ErrEmptyCustomerName} {
		if errors.Is(err, validation) {
			t.Fatalf("save failure must not look like a validation error (%v)", validation)
		}
	}
}
