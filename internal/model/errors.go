// Package model define as entidades de domínio e os erros compartilhados
// entre as camadas da aplicação.
package model

import "errors"

// Erros de domínio. O handler converte cada um no status HTTP adequado.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrCustomerHasOrders  = errors.New("customer has orders and cannot be deleted")
	ErrCustomerNotFound   = errors.New("customer not found")
	ErrOrderNotEditable   = errors.New("only PENDING orders can be edited")
	ErrConcurrentUpdate   = errors.New("resource was modified by another request, please retry")

	// Mensagem única para e-mail inexistente e senha errada: não revela
	// quais e-mails estão cadastrados.
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	// Depois que o primeiro usuário existe, só usuários logados cadastram outros.
	ErrAuthRequired = errors.New("authentication required: only logged-in users can register new users")
	// O setor do usuário não permite a ação.
	ErrForbidden = errors.New("forbidden: your role does not allow this action")
	// O sistema precisa ter sempre pelo menos um ADMIN.
	ErrLastAdmin = errors.New("cannot change the role of the last ADMIN")
)

// StatusTransitionError indica uma mudança de status não permitida.
type StatusTransitionError struct {
	From, To OrderStatus
}

func (e *StatusTransitionError) Error() string {
	return "cannot change order status from " + string(e.From) + " to " + string(e.To)
}

// ValidationError lista os campos inválidos e o motivo de cada um.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }
