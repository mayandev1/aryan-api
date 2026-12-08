// Package routes registra todas as rotas HTTP da API.
package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/mayandev1/aryan-api/internal/handler"
)

// Handlers agrupa os handlers usados pelas rotas.
type Handlers struct {
	Health *handler.HealthHandler
}

// New monta o roteador com os middlewares globais e as rotas.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	r.Get("/health", h.Health.Check)

	return r
}
