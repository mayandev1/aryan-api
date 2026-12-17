package service

import (
	"context"

	"github.com/mayandev1/aryan-api/internal/model"
)

// UserService gerencia os usuários já cadastrados (uso exclusivo de ADMIN,
// garantido nas rotas).
type UserService struct {
	users UserRepository
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) List(ctx context.Context, limit, offset int) ([]model.User, error) {
	return s.users.List(ctx, limit, offset)
}

// UpdateRole muda o setor de um usuário. O repositório recusa a mudança se
// ela deixar o sistema sem nenhum ADMIN.
func (s *UserService) UpdateRole(ctx context.Context, id string, in model.UpdateRoleInput) (model.User, error) {
	if !in.Role.IsValid() {
		return model.User{}, &model.ValidationError{Fields: map[string]string{"role": roleChoices}}
	}
	return s.users.UpdateRole(ctx, id, in.Role)
}
