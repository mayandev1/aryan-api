// Comando api inicia o servidor HTTP da ARYAN API.
//
// As anotações abaixo (@title, @version...) são lidas pelo swag para gerar
// a documentação OpenAPI em docs/. Para regenerar: swag init -g cmd/api/main.go
//
//	@title			ARYAN API
//	@version		1.0
//	@description	RESTful API for customer and order management built with Go and PostgreSQL.
//	@description
//	@description				**How to test here:** every endpoint already has "Try it out" enabled.
//	@description				1. `POST /auth/register` to create a user (the first user needs no token and is always ADMIN; after that, only an ADMIN registers users and picks their role: ADMIN, SALES, LOGISTICS or FINANCE).
//	@description				2. `POST /auth/login` with the same email and password: the token is filled in automatically (padlocks turn closed).
//	@description				3. Call any `/customers` or `/orders` endpoint and click **Execute** to see the JSON response.
//	@license.name				MIT
//	@license.url				https://github.com/mayandev1/aryan-api/blob/main/LICENSE
//	@BasePath					/
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Type "Bearer " followed by the token returned by POST /auth/login.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mayandev1/aryan-api/internal/config"
	"github.com/mayandev1/aryan-api/internal/database"
	"github.com/mayandev1/aryan-api/internal/handler"
	"github.com/mayandev1/aryan-api/internal/middleware"
	"github.com/mayandev1/aryan-api/internal/repository"
	"github.com/mayandev1/aryan-api/internal/routes"
	"github.com/mayandev1/aryan-api/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx é cancelado quando o processo recebe Ctrl+C ou SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Montagem das camadas: repository -> service -> handler.
	customerRepo := repository.NewCustomerRepository(pool)
	customerSvc := service.NewCustomerService(customerRepo)

	orderRepo := repository.NewOrderRepository(pool)
	orderSvc := service.NewOrderService(orderRepo, customerRepo)

	userRepo := repository.NewUserRepository(pool)
	authSvc, err := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		return err
	}

	router := routes.New(routes.Handlers{
		Health:    handler.NewHealthHandler(pool),
		Auth:      handler.NewAuthHandler(authSvc),
		Customers: handler.NewCustomerHandler(customerSvc),
		Orders:    handler.NewOrderHandler(orderSvc),
		Users:     handler.NewUserHandler(service.NewUserService(userRepo)),
	}, authSvc, routes.Options{
		// 5 tentativas seguidas por IP; depois, 1 a cada 12 segundos.
		AuthRateLimiter: middleware.NewRateLimiter(12*time.Second, 5),
		EnableSwagger:   !cfg.IsProduction(),
	})

	if cfg.IsProduction() && strings.Contains(cfg.DatabaseURL, "sslmode=disable") {
		slog.Warn("production database connection is not encrypted: use sslmode=require or verify-full")
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.AppHost, cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server started", "addr", srv.Addr, "env", cfg.Env, "swagger", !cfg.IsProduction())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
	}

	// Desligamento gracioso: espera as requisições em andamento terminarem.
	slog.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
