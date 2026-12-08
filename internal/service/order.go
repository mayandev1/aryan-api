package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mayandev1/aryan-api/internal/model"
)

const maxDescriptionLength = 255

// Até 10 dígitos inteiros e 2 decimais: cabe em NUMERIC(12,2) e não aceita
// negativos nem notação científica.
var amountPattern = regexp.MustCompile(`^\d{1,10}(\.\d{1,2})?$`)

// OrderRepository é o que o serviço de pedidos precisa da camada de dados.
type OrderRepository interface {
	Create(ctx context.Context, in model.CreateOrderInput) (model.Order, error)
	List(ctx context.Context, limit, offset int) ([]model.Order, error)
	ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error)
	GetByID(ctx context.Context, id string) (model.Order, error)
	Update(ctx context.Context, id string, in model.UpdateOrderInput) (model.Order, error)
}

// CustomerGetter permite verificar se um cliente existe.
type CustomerGetter interface {
	GetByID(ctx context.Context, id string) (model.Customer, error)
}

// OrderService aplica as regras de negócio de pedidos.
type OrderService struct {
	orders    OrderRepository
	customers CustomerGetter
}

func NewOrderService(orders OrderRepository, customers CustomerGetter) *OrderService {
	return &OrderService{orders: orders, customers: customers}
}

func (s *OrderService) Create(ctx context.Context, in model.CreateOrderInput) (model.Order, error) {
	var v validator

	in.CustomerID = strings.ToLower(strings.TrimSpace(in.CustomerID))
	if !model.IsValidUUID(in.CustomerID) {
		v.add("customer_id", "must be a valid UUID")
	}
	in.Description = normalizeDescription(&v, in.Description)
	in.TotalAmount = normalizeAmount(&v, in.TotalAmount)

	if err := v.err(); err != nil {
		return model.Order{}, err
	}
	return s.orders.Create(ctx, in)
}

func (s *OrderService) List(ctx context.Context, limit, offset int) ([]model.Order, error) {
	return s.orders.List(ctx, limit, offset)
}

// ListByCustomer devolve 404 se o cliente não existir, em vez de uma lista
// vazia que esconderia um ID errado.
func (s *OrderService) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error) {
	if _, err := s.customers.GetByID(ctx, customerID); err != nil {
		return nil, err
	}
	return s.orders.ListByCustomer(ctx, customerID, limit, offset)
}

func (s *OrderService) GetByID(ctx context.Context, id string) (model.Order, error) {
	return s.orders.GetByID(ctx, id)
}

func (s *OrderService) Update(ctx context.Context, id string, in model.UpdateOrderInput) (model.Order, error) {
	var v validator
	in.Description = normalizeDescription(&v, in.Description)
	in.TotalAmount = normalizeAmount(&v, in.TotalAmount)
	if err := v.err(); err != nil {
		return model.Order{}, err
	}
	return s.orders.Update(ctx, id, in)
}

func normalizeDescription(v *validator, description string) string {
	description = strings.TrimSpace(description)
	switch {
	case description == "":
		v.add("description", "is required")
	case utf8.RuneCountInString(description) > maxDescriptionLength:
		v.add("description", fmt.Sprintf("must have at most %d characters", maxDescriptionLength))
	}
	return description
}

func normalizeAmount(v *validator, amount json.Number) json.Number {
	switch {
	case amount == "":
		v.add("total_amount", "is required")
	case !amountPattern.MatchString(amount.String()):
		v.add("total_amount", "must be a non-negative number with at most 2 decimal places and 10 integer digits")
	}
	return amount
}
