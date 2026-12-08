package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mayandev1/aryan-api/internal/model"
)

// total_amount é lido como texto para preservar o valor decimal exato.
const orderColumns = "id, customer_id, description, status, total_amount::text, created_at, updated_at"

// OrderRepository persiste pedidos na tabela orders.
type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

func scanOrder(row pgx.Row) (model.Order, error) {
	var (
		o      model.Order
		amount string
	)
	err := row.Scan(&o.ID, &o.CustomerID, &o.Description, &o.Status, &amount, &o.CreatedAt, &o.UpdatedAt)
	o.TotalAmount = json.Number(amount)
	return o, err
}

func (r *OrderRepository) Create(ctx context.Context, in model.CreateOrderInput) (model.Order, error) {
	// $3::text::numeric: o valor viaja como texto e o PostgreSQL converte
	// para NUMERIC, sem passar por float.
	row := r.db.QueryRow(ctx,
		`INSERT INTO orders (customer_id, description, total_amount)
		 VALUES ($1, $2, $3::text::numeric)
		 RETURNING `+orderColumns,
		in.CustomerID, in.Description, in.TotalAmount.String())

	o, err := scanOrder(row)
	if err != nil {
		if isForeignKeyViolation(err, "orders_customer_id_fkey") {
			return model.Order{}, model.ErrCustomerNotFound
		}
		return model.Order{}, fmt.Errorf("creating order: %w", mapError(err))
	}
	return o, nil
}

func (r *OrderRepository) List(ctx context.Context, limit, offset int) ([]model.Order, error) {
	return r.query(ctx,
		`SELECT `+orderColumns+`
		 FROM orders
		 ORDER BY created_at DESC, id
		 LIMIT $1 OFFSET $2`,
		limit, offset)
}

func (r *OrderRepository) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error) {
	return r.query(ctx,
		`SELECT `+orderColumns+`
		 FROM orders
		 WHERE customer_id = $1
		 ORDER BY created_at DESC, id
		 LIMIT $2 OFFSET $3`,
		customerID, limit, offset)
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (model.Order, error) {
	row := r.db.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id = $1`, id)

	o, err := scanOrder(row)
	if err != nil {
		return model.Order{}, fmt.Errorf("getting order: %w", mapError(err))
	}
	return o, nil
}

func (r *OrderRepository) Update(ctx context.Context, id string, in model.UpdateOrderInput) (model.Order, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE orders
		 SET description = $2, total_amount = $3::text::numeric, updated_at = now()
		 WHERE id = $1
		 RETURNING `+orderColumns,
		id, in.Description, in.TotalAmount.String())

	o, err := scanOrder(row)
	if err != nil {
		return model.Order{}, fmt.Errorf("updating order: %w", mapError(err))
	}
	return o, nil
}

func (r *OrderRepository) query(ctx context.Context, sql string, args ...any) ([]model.Order, error) {
	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("listing orders: %w", err)
	}
	defer rows.Close()

	orders := []model.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing orders: %w", err)
	}
	return orders, nil
}
