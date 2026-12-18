package usecase

import (
	"time"

	"github.com/truecloud-challenge/orders/internal/entity"
)

// CreateOrderInputDTO define os dados de entrada para criação de um pedido.
// Price e Tax chegam como texto decimal ("150.00") e são convertidos para centavos
// pelo domínio, sem passar por float64.
type CreateOrderInputDTO struct {
	CustomerName string
	Price        string
	Tax          string
}

// OrderOutputDTO representa um pedido retornado pelos casos de uso para os adaptadores.
// Os valores monetários já saem na forma canônica com 2 casas ("150.00"), formatados
// em um único lugar para serem idênticos em REST, gRPC e GraphQL.
type OrderOutputDTO struct {
	ID           string
	CustomerName string
	Price        string
	Tax          string
	FinalPrice   string
	CreatedAt    string
}

func toOrderOutputDTO(o entity.Order) OrderOutputDTO {
	return OrderOutputDTO{
		ID:           o.ID,
		CustomerName: o.CustomerName,
		Price:        o.Price.String(),
		Tax:          o.Tax.String(),
		FinalPrice:   o.FinalPrice.String(),
		CreatedAt:    o.CreatedAt.UTC().Format(time.RFC3339),
	}
}
