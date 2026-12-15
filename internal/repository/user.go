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

// bootstrapLockID identifica o lock usado no cadastro do primeiro usuário.
// Qualquer número fixo serve; ele só precisa ser o mesmo em todas as chamadas.
const bootstrapLockID = 7_241_001

// HasUsers informa se já existe algum usuário cadastrado.
func (r *UserRepository) HasUsers(ctx context.Context) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("checking users: %w", err)
	}
	return exists, nil
}

// CreateFirst cria o usuário somente se a tabela estiver vazia.
//
// Sem o lock, duas requisições simultâneas poderiam ver a tabela vazia e
// ambas criarem um "primeiro" usuário. pg_advisory_xact_lock faz as
// transações passarem uma de cada vez por este trecho; o lock é liberado
// automaticamente no COMMIT ou ROLLBACK.
func (r *UserRepository) CreateFirst(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.User{}, fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sem efeito depois do Commit

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLockID); err != nil {
		return model.User{}, fmt.Errorf("acquiring bootstrap lock: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return model.User{}, fmt.Errorf("checking users: %w", err)
	}
	if exists {
		return model.User{}, model.ErrAuthRequired
	}

	row := tx.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING `+userColumns,
		name, email, passwordHash)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("creating first user: %w", mapError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return model.User{}, fmt.Errorf("committing first user: %w", err)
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
