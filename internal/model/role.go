package model

// Role é o setor do usuário, que define o que ele pode fazer na API.
type Role string

const (
	RoleAdmin     Role = "ADMIN"     // tudo, inclusive gerenciar usuários
	RoleSales     Role = "SALES"     // clientes e pedidos (criar, editar, confirmar, cancelar)
	RoleLogistics Role = "LOGISTICS" // andamento da entrega dos pedidos
	RoleFinance   Role = "FINANCE"   // somente leitura
)

// IsValid informa se o setor é um dos conhecidos.
func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleSales, RoleLogistics, RoleFinance:
		return true
	}
	return false
}

// Principal é o usuário autenticado de uma requisição.
type Principal struct {
	UserID string
	Role   Role
}
