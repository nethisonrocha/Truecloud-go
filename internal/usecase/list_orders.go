package usecase

import (
	"context"
	"fmt"

	"github.com/truecloud-challenge/orders/internal/entity"
)

// OrderLister define a interface pequena no pacote consumidor para leitura de pedidos.
type OrderLister interface {
	FindAll(ctx context.Context) ([]entity.Order, error)
}

// ListOrdersUseCase é o único caso de uso compartilhado por REST, gRPC e GraphQL.
type ListOrdersUseCase struct {
	repo OrderLister
}

// NewListOrdersUseCase instancia ListOrdersUseCase com o repositório injetado.
func NewListOrdersUseCase(repo OrderLister) *ListOrdersUseCase {
	return &ListOrdersUseCase{repo: repo}
}

// Execute consulta os pedidos e converte para DTOs, propagando erros de leitura.
func (uc *ListOrdersUseCase) Execute(ctx context.Context) ([]OrderOutputDTO, error) {
	orders, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	output := make([]OrderOutputDTO, 0, len(orders))
	for _, order := range orders {
		output = append(output, toOrderOutputDTO(order))
	}

	return output, nil
}
