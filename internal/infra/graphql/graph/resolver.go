package graph

import (
	"context"

	"github.com/truecloud-challenge/orders/internal/usecase"
)

// ListOrdersExecutor e a dependencia minima que este adaptador exige do caso de uso de listagem.
type ListOrdersExecutor interface {
	Execute(ctx context.Context) ([]usecase.OrderOutputDTO, error)
}

// Resolver mantém a dependência do caso de uso único de listagem para os resolvers GraphQL.
type Resolver struct {
	listOrdersUC ListOrdersExecutor
}

// NewResolver instancia o Resolver com ListOrdersUseCase injetado.
func NewResolver(listUC ListOrdersExecutor) *Resolver {
	return &Resolver{
		listOrdersUC: listUC,
	}
}
