package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/truecloud-challenge/orders/internal/entity"
)

// OrderCreator define a interface mínima necessária para persistir um pedido.
type OrderCreator interface {
	Save(ctx context.Context, order entity.Order) error
}

// CreateOrderUseCase encapsula a regra de negócio de criação de pedidos.
type CreateOrderUseCase struct {
	repo OrderCreator
}

// NewCreateOrderUseCase instancia CreateOrderUseCase com sua dependência injetada.
func NewCreateOrderUseCase(repo OrderCreator) *CreateOrderUseCase {
	return &CreateOrderUseCase{repo: repo}
}

// Execute valida os dados, cria a entidade Order e a persiste no repositório.
func (uc *CreateOrderUseCase) Execute(ctx context.Context, input CreateOrderInputDTO) (OrderOutputDTO, error) {
	price, err := entity.ParseMoney(input.Price)
	if err != nil {
		return OrderOutputDTO{}, fmt.Errorf("price: %w", err)
	}
	tax, err := entity.ParseMoney(input.Tax)
	if err != nil {
		return OrderOutputDTO{}, fmt.Errorf("tax: %w", err)
	}

	order, err := entity.NewOrder(
		uuid.NewString(),
		input.CustomerName,
		price,
		tax,
		time.Now().UTC(),
	)
	if err != nil {
		return OrderOutputDTO{}, err
	}

	if err := uc.repo.Save(ctx, order); err != nil {
		return OrderOutputDTO{}, fmt.Errorf("save order: %w", err)
	}

	return toOrderOutputDTO(order), nil
}
