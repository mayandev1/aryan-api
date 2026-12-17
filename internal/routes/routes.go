// Package routes registra todas as rotas HTTP da API.
package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	_ "github.com/mayandev1/aryan-api/docs" // registra a especificação gerada pelo swag
	"github.com/mayandev1/aryan-api/internal/handler"
	"github.com/mayandev1/aryan-api/internal/middleware"
	"github.com/mayandev1/aryan-api/internal/model"
)

// Setores que podem alterar clientes e pedidos. Os demais setores logados
// (LOGISTICS e FINANCE) só consultam; LOGISTICS também muda o status de
// entrega, regra refinada por status em OrderService.UpdateStatus.
var (
	writers        = middleware.RequireRole(model.RoleAdmin, model.RoleSales)
	statusChangers = middleware.RequireRole(model.RoleAdmin, model.RoleSales, model.RoleLogistics)
	adminOnly      = middleware.RequireRole(model.RoleAdmin)
)

// Handlers agrupa os handlers usados pelas rotas.
type Handlers struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Customers *handler.CustomerHandler
	Orders    *handler.OrderHandler
	Users     *handler.UserHandler
}

// Options ajusta comportamentos que mudam entre ambientes e nos testes.
type Options struct {
	// AuthRateLimiter limita /auth/login e /auth/register por IP.
	// nil desativa o limite (usado nos testes de integração).
	AuthRateLimiter *middleware.RateLimiter

	// EnableSwagger serve a documentação interativa em /swagger.
	// Desligado em produção: lá ela expõe o mapa da API e guarda o token
	// no navegador.
	EnableSwagger bool
}

// New monta o roteador com os middlewares globais e as rotas.
// Rotas públicas: /health, /swagger, /auth/register e /auth/login. As demais
// exigem token JWT, e cada uma aceita só os setores indicados.
func New(h Handlers, tokens middleware.TokenValidator, opts Options) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.SecurityHeaders)

	// Rotas públicas
	r.Get("/health", h.Health.Check)
	if opts.EnableSwagger {
		r.Get("/swagger", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
		r.Get("/swagger/*", swaggerHandler())
	}

	r.Group(func(r chi.Router) {
		if opts.AuthRateLimiter != nil {
			r.Use(opts.AuthRateLimiter.Middleware)
		}
		// Cadastro: sem token só cria o primeiro usuário (o handler decide).
		r.With(middleware.OptionalAuthenticate(tokens)).Post("/auth/register", h.Auth.Register)
		r.Post("/auth/login", h.Auth.Login)
	})

	// Rotas privadas
	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate(tokens))

		r.Get("/auth/me", h.Auth.Me)

		// Leitura: qualquer setor. Escrita: ADMIN e SALES.
		r.Route("/customers", func(r chi.Router) {
			r.Get("/", h.Customers.List)
			r.Get("/{id}", h.Customers.Get)
			r.Get("/{id}/orders", h.Orders.ListByCustomer)
			r.With(writers).Post("/", h.Customers.Create)
			r.With(writers).Put("/{id}", h.Customers.Update)
			r.With(writers).Delete("/{id}", h.Customers.Delete)
		})

		r.Route("/orders", func(r chi.Router) {
			r.Get("/", h.Orders.List)
			r.Get("/{id}", h.Orders.Get)
			r.With(writers).Post("/", h.Orders.Create)
			r.With(writers).Put("/{id}", h.Orders.Update)
			r.With(writers).Post("/{id}/cancel", h.Orders.Cancel)
			r.With(statusChangers).Patch("/{id}/status", h.Orders.UpdateStatus)
		})

		r.Route("/users", func(r chi.Router) {
			r.Use(adminOnly)
			r.Get("/", h.Users.List)
			r.Patch("/{id}/role", h.Users.UpdateRole)
		})
	})

	return r
}
