package entity

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyID           = errors.New("order id is required")
	ErrEmptyCustomerName = errors.New("customer name is required")
	ErrInvalidPrice      = errors.New("price must be greater than zero")
	ErrInvalidTax        = errors.New("tax cannot be negative")
)

// Order representa a entidade central de negócio de um pedido.
// Os valores monetários são centavos (Money), o que mantém as contas exatas.
type Order struct {
	ID           string
	CustomerName string
	Price        Money
	Tax          Money
	FinalPrice   Money
	CreatedAt    time.Time
}

// NewOrder constrói um pedido válido, calcula o preço final e garante suas invariantes.
func NewOrder(id, customerName string, price, tax Money, createdAt time.Time) (Order, error) {
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	order := Order{
		ID:           strings.TrimSpace(id),
		CustomerName: strings.TrimSpace(customerName),
		Price:        price,
		Tax:          tax,
		FinalPrice:   price + tax,
		CreatedAt:    createdAt.UTC().Truncate(time.Second),
	}

	if err := order.Validate(); err != nil {
		return Order{}, err
	}
	return order, nil
}

// Validate verifica as regras de integridade do domínio.
func (o Order) Validate() error {
	if o.ID == "" {
		return ErrEmptyID
	}
	if o.CustomerName == "" {
		return ErrEmptyCustomerName
	}
	if o.Price <= 0 {
		return ErrInvalidPrice
	}
	if o.Tax < 0 {
		return ErrInvalidTax
	}
	if o.Price > MaxAmount || o.Tax > MaxAmount || o.FinalPrice > MaxAmount {
		return ErrAmountTooLarge
	}
	return nil
}
