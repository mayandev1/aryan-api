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

// statusRoles define qual setor pode levar um pedido a cada status.
// Vendas fecha ou desfaz a venda; Logística cuida do andamento da entrega.
// ADMIN pode tudo. PENDING não aparece porque nenhum pedido volta a ele.
var statusRoles = map[model.OrderStatus][]model.Role{
	model.OrderStatusConfirmed:  {model.RoleAdmin, model.RoleSales},
	model.OrderStatusCancelled:  {model.RoleAdmin, model.RoleSales},
	model.OrderStatusProcessing: {model.RoleAdmin, model.RoleLogistics},
	model.OrderStatusShipped:    {model.RoleAdmin, model.RoleLogistics},
	model.OrderStatusDelivered:  {model.RoleAdmin, model.RoleLogistics},
}

func canSetStatus(role model.Role, to model.OrderStatus) bool {
	return slices.Contains(statusRoles[to], role)
}
