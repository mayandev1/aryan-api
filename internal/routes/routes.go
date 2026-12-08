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
	Health    *handler.HealthHandler
	Customers *handler.CustomerHandler
	Orders    *handler.OrderHandler
}

// New monta o roteador com os middlewares globais e as rotas.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	r.Get("/health", h.Health.Check)

	r.Route("/customers", func(r chi.Router) {
		r.Post("/", h.Customers.Create)
		r.Get("/", h.Customers.List)
		r.Get("/{id}", h.Customers.Get)
		r.Put("/{id}", h.Customers.Update)
		r.Delete("/{id}", h.Customers.Delete)
		r.Get("/{id}/orders", h.Orders.ListByCustomer)
	})

	r.Route("/orders", func(r chi.Router) {
		r.Post("/", h.Orders.Create)
		r.Get("/", h.Orders.List)
		r.Get("/{id}", h.Orders.Get)
		r.Put("/{id}", h.Orders.Update)
		r.Patch("/{id}/status", h.Orders.UpdateStatus)
		r.Post("/{id}/cancel", h.Orders.Cancel)
	})

	return r
}
