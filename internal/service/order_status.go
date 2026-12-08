package service

import (
	"slices"

	"github.com/mayandev1/aryan-api/internal/model"
)

// allowedTransitions define o fluxo de vida de um pedido:
//
//	PENDING -> CONFIRMED -> PROCESSING -> SHIPPED -> DELIVERED
//	   \___________\______________\-----> CANCELLED
//
// Um pedido pode ser cancelado até sair para entrega (SHIPPED).
// DELIVERED e CANCELLED são estados finais: não há transição a partir deles.
var allowedTransitions = map[model.OrderStatus][]model.OrderStatus{
	model.OrderStatusPending:    {model.OrderStatusConfirmed, model.OrderStatusCancelled},
	model.OrderStatusConfirmed:  {model.OrderStatusProcessing, model.OrderStatusCancelled},
	model.OrderStatusProcessing: {model.OrderStatusShipped, model.OrderStatusCancelled},
	model.OrderStatusShipped:    {model.OrderStatusDelivered},
}

func canTransition(from, to model.OrderStatus) bool {
	return slices.Contains(allowedTransitions[from], to)
}
