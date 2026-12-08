package model

import (
	"encoding/json"
	"time"
)

// OrderStatus representa a etapa em que o pedido está.
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "PENDING"
	OrderStatusConfirmed  OrderStatus = "CONFIRMED"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusShipped    OrderStatus = "SHIPPED"
	OrderStatusDelivered  OrderStatus = "DELIVERED"
	OrderStatusCancelled  OrderStatus = "CANCELLED"
)

// IsValid informa se o status é um dos valores conhecidos.
func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPending, OrderStatusConfirmed, OrderStatusProcessing,
		OrderStatusShipped, OrderStatusDelivered, OrderStatusCancelled:
		return true
	}
	return false
}

// Order é um pedido feito por um cliente.
//
// TotalAmount usa json.Number para trafegar o valor como número decimal
// exato (ex.: 99.90), sem os arredondamentos de float64.
type Order struct {
	ID          string      `json:"id" example:"9b2e7c1a-4d3f-4a5b-8c6d-7e8f9a0b1c2d"`
	CustomerID  string      `json:"customer_id" example:"3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60"`
	Description string      `json:"description" example:"Notebook 14 polegadas"`
	Status      OrderStatus `json:"status" example:"PENDING"`
	TotalAmount json.Number `json:"total_amount" swaggertype:"number" example:"3499.90"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// CreateOrderInput são os dados aceitos para criar um pedido.
type CreateOrderInput struct {
	CustomerID  string      `json:"customer_id" example:"3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60"`
	Description string      `json:"description" example:"Notebook 14 polegadas"`
	TotalAmount json.Number `json:"total_amount" swaggertype:"number" example:"3499.90"`
}

// UpdateOrderStatusInput é o corpo da requisição de mudança de status.
type UpdateOrderStatusInput struct {
	Status OrderStatus `json:"status" enums:"PENDING,CONFIRMED,PROCESSING,SHIPPED,DELIVERED,CANCELLED" example:"CONFIRMED"`
}

// UpdateOrderInput são os dados que podem ser alterados em um pedido.
type UpdateOrderInput struct {
	Description string      `json:"description" example:"Notebook 14 polegadas + mouse"`
	TotalAmount json.Number `json:"total_amount" swaggertype:"number" example:"3599.90"`
}
