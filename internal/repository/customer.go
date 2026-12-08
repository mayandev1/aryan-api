package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mayandev1/aryan-api/internal/model"
)

const customerColumns = "id, name, email, phone, created_at, updated_at"

// CustomerRepository persiste clientes na tabela customers.
type CustomerRepository struct {
	db *pgxpool.Pool
}

func NewCustomerRepository(db *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func scanCustomer(row pgx.Row) (model.Customer, error) {
	var c model.Customer
	err := row.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *CustomerRepository) Create(ctx context.Context, in model.CustomerInput) (model.Customer, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO customers (name, email, phone)
		 VALUES ($1, $2, $3)
		 RETURNING `+customerColumns,
		in.Name, in.Email, in.Phone)

	c, err := scanCustomer(row)
	if err != nil {
		return model.Customer{}, fmt.Errorf("creating customer: %w", mapError(err))
	}
	return c, nil
}

func (r *CustomerRepository) List(ctx context.Context, limit, offset int) ([]model.Customer, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+customerColumns+`
		 FROM customers
		 ORDER BY created_at DESC, id
		 LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing customers: %w", err)
	}
	defer rows.Close()

	customers := []model.Customer{}
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning customer: %w", err)
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing customers: %w", err)
	}
	return customers, nil
}

func (r *CustomerRepository) GetByID(ctx context.Context, id string) (model.Customer, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+customerColumns+` FROM customers WHERE id = $1`, id)

	c, err := scanCustomer(row)
	if err != nil {
		return model.Customer{}, fmt.Errorf("getting customer: %w", mapError(err))
	}
	return c, nil
}

func (r *CustomerRepository) Update(ctx context.Context, id string, in model.CustomerInput) (model.Customer, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE customers
		 SET name = $2, email = $3, phone = $4, updated_at = now()
		 WHERE id = $1
		 RETURNING `+customerColumns,
		id, in.Name, in.Email, in.Phone)

	c, err := scanCustomer(row)
	if err != nil {
		return model.Customer{}, fmt.Errorf("updating customer: %w", mapError(err))
	}
	return c, nil
}

func (r *CustomerRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM customers WHERE id = $1`, id)
	if err != nil {
		if isForeignKeyViolation(err, "orders_customer_id_fkey") {
			return model.ErrCustomerHasOrders
		}
		return fmt.Errorf("deleting customer: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}
