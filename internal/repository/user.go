package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mayandev1/aryan-api/internal/model"
)

const userColumns = "id, name, email, password_hash, created_at, updated_at"

// UserRepository persiste usuários na tabela users.
type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func scanUser(row pgx.Row) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *UserRepository) Create(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING `+userColumns,
		name, email, passwordHash)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("creating user: %w", mapError(err))
	}
	return u, nil
}

// GetByEmail busca sem diferenciar maiúsculas/minúsculas, usando o mesmo
// lower(email) do índice único (users_email_unique_idx).
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(email) = lower($1)`, email)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("getting user by email: %w", mapError(err))
	}
	return u, nil
}
