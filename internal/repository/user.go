package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mayandev1/aryan-api/internal/model"
)

const userColumns = "id, name, email, role, password_hash, created_at, updated_at"

// UserRepository persiste usuários na tabela users.
type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func scanUser(row pgx.Row) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *UserRepository) Create(ctx context.Context, name, email, passwordHash string, role model.Role) (model.User, error) {
	row := r.db.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash, role)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+userColumns,
		name, email, passwordHash, role)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("creating user: %w", mapError(err))
	}
	return u, nil
}

// usersLockID identifica o lock usado nas operações que dependem de quantos
// usuários (ou administradores) existem: o cadastro do primeiro usuário e a
// troca de setor. Qualquer número fixo serve; ele só precisa ser o mesmo em
// todas as chamadas.
const usersLockID = 7_241_001

// HasUsers informa se já existe algum usuário cadastrado.
func (r *UserRepository) HasUsers(ctx context.Context) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("checking users: %w", err)
	}
	return exists, nil
}

// CreateFirst cria o usuário, sempre como ADMIN, somente se a tabela estiver
// vazia.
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

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, usersLockID); err != nil {
		return model.User{}, fmt.Errorf("acquiring users lock: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return model.User{}, fmt.Errorf("checking users: %w", err)
	}
	if exists {
		return model.User{}, model.ErrAuthRequired
	}

	row := tx.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash, role)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+userColumns,
		name, email, passwordHash, model.RoleAdmin)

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

func (r *UserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("getting user: %w", mapError(err))
	}
	return u, nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]model.User, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+userColumns+`
		 FROM users
		 ORDER BY created_at, id
		 LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	return users, nil
}

// UpdateRole muda o setor de um usuário, garantindo que o sistema nunca
// fique sem ADMIN.
//
// O lock é necessário: sem ele, dois ADMINs poderiam rebaixar um ao outro ao
// mesmo tempo; cada transação veria o outro ainda como ADMIN e as duas
// seriam aceitas, deixando o sistema sem nenhum.
func (r *UserRepository) UpdateRole(ctx context.Context, id string, role model.Role) (model.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.User{}, fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sem efeito depois do Commit

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, usersLockID); err != nil {
		return model.User{}, fmt.Errorf("acquiring users lock: %w", err)
	}

	var current model.Role
	if err := tx.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, id).Scan(&current); err != nil {
		return model.User{}, fmt.Errorf("getting user role: %w", mapError(err))
	}

	if current == model.RoleAdmin && role != model.RoleAdmin {
		var otherAdmins int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM users WHERE role = $1 AND id <> $2`,
			model.RoleAdmin, id).Scan(&otherAdmins); err != nil {
			return model.User{}, fmt.Errorf("counting admins: %w", err)
		}
		if otherAdmins == 0 {
			return model.User{}, model.ErrLastAdmin
		}
	}

	row := tx.QueryRow(ctx,
		`UPDATE users SET role = $2, updated_at = now()
		 WHERE id = $1
		 RETURNING `+userColumns,
		id, role)

	u, err := scanUser(row)
	if err != nil {
		return model.User{}, fmt.Errorf("updating user role: %w", mapError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return model.User{}, fmt.Errorf("committing role change: %w", err)
	}
	return u, nil
}
