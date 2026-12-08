package service

import (
	"context"

	"github.com/mayandev1/aryan-api/internal/model"
)

// CustomerRepository é o que o serviço precisa da camada de dados.
// Definir a interface aqui (no consumidor) permite trocar o repositório
// por um falso nos testes unitários.
type CustomerRepository interface {
	Create(ctx context.Context, in model.CustomerInput) (model.Customer, error)
	List(ctx context.Context, limit, offset int) ([]model.Customer, error)
	GetByID(ctx context.Context, id string) (model.Customer, error)
	Update(ctx context.Context, id string, in model.CustomerInput) (model.Customer, error)
	Delete(ctx context.Context, id string) error
}

// CustomerService aplica as regras de negócio de clientes.
type CustomerService struct {
	repo CustomerRepository
}

func NewCustomerService(repo CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) Create(ctx context.Context, in model.CustomerInput) (model.Customer, error) {
	in, err := validateCustomerInput(in)
	if err != nil {
		return model.Customer{}, err
	}
	return s.repo.Create(ctx, in)
}

func (s *CustomerService) List(ctx context.Context, limit, offset int) ([]model.Customer, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *CustomerService) GetByID(ctx context.Context, id string) (model.Customer, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CustomerService) Update(ctx context.Context, id string, in model.CustomerInput) (model.Customer, error) {
	in, err := validateCustomerInput(in)
	if err != nil {
		return model.Customer{}, err
	}
	return s.repo.Update(ctx, id, in)
}

// Delete exclui o cliente. Se ele tiver pedidos, o banco bloqueia a exclusão
// (ON DELETE RESTRICT) e o repositório devolve model.ErrCustomerHasOrders.
func (s *CustomerService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
