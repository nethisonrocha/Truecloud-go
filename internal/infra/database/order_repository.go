package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/usecase"
)

// Garante em tempo de compilação que o repositório implementa as interfaces
// definidas pelo caso de uso. Se a assinatura mudar, o build quebra aqui.
var (
	_ usecase.OrderLister  = (*OrderRepository)(nil)
	_ usecase.OrderCreator = (*OrderRepository)(nil)
)

// OrderRepository implementa persistência de pedidos em PostgreSQL.
// Satisfaz usecase.OrderCreator e usecase.OrderLister.
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository cria uma nova instância de OrderRepository.
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Save persiste um novo pedido na tabela orders.
func (r *OrderRepository) Save(ctx context.Context, order entity.Order) error {
	const query = `
		INSERT INTO orders (id, customer_name, price, tax, final_price, created_at)
		VALUES ($1, $2, $3::numeric, $4::numeric, $5::numeric, $6)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		order.ID,
		order.CustomerName,
		order.Price.String(), // texto decimal exato ("150.00") para a coluna NUMERIC(12,2)
		order.Tax.String(),
		order.FinalPrice.String(),
		order.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}
	return nil
}

// FindAll consulta todos os pedidos persistidos e propaga erros de leitura.
// Os valores NUMERIC(12,2) são lidos já em centavos (BIGINT), sem passar por float64.
func (r *OrderRepository) FindAll(ctx context.Context) ([]entity.Order, error) {
	const query = `
		SELECT id, customer_name,
		       (price * 100)::BIGINT, (tax * 100)::BIGINT, (final_price * 100)::BIGINT,
		       created_at
		FROM orders
		ORDER BY created_at ASC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	orders := make([]entity.Order, 0)
	for rows.Next() {
		var o entity.Order
		if err := rows.Scan(
			&o.ID,
			&o.CustomerName,
			&o.Price,
			&o.Tax,
			&o.FinalPrice,
			&o.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		o.CreatedAt = o.CreatedAt.UTC()
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders rows: %w", err)
	}

	return orders, nil
}
