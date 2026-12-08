// Package repository concentra o acesso ao PostgreSQL. Todas as consultas
// usam parâmetros ($1, $2...), nunca concatenação de valores no SQL.
package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mayandev1/aryan-api/internal/model"
)

// Códigos de erro do PostgreSQL usados pela aplicação.
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// mapError converte erros conhecidos do banco em erros de domínio.
func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		switch pgErr.ConstraintName {
		case "customers_email_unique_idx", "users_email_unique_idx":
			return model.ErrEmailAlreadyExists
		}
	}
	return err
}

func isForeignKeyViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == pgForeignKeyViolation &&
		pgErr.ConstraintName == constraint
}
