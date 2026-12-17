// Package tests contém testes de integração: sobem a API completa (rotas,
// services e repositórios reais) contra um banco PostgreSQL de teste.
//
// Banco usado: TEST_DATABASE_URL, ou, se não definida, a DATABASE_URL do
// .env com o sufixo "_test" no nome do banco (aryan_db -> aryan_db_test).
// Por segurança, os testes só rodam em bancos cujo nome termina em "_test",
// porque o schema é apagado e recriado a cada execução.
//
// Sem banco de teste disponível, os testes são pulados (skip), não falham.
package tests

import (
	"context"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/mayandev1/aryan-api/internal/handler"
	"github.com/mayandev1/aryan-api/internal/repository"
	"github.com/mayandev1/aryan-api/internal/routes"
	"github.com/mayandev1/aryan-api/internal/service"
)

const testJWTSecret = "integration-test-secret-with-32-chars!!"

var (
	db         *pgxpool.Pool
	server     *httptest.Server
	skipReason string
)

func TestMain(m *testing.M) {
	if err := setup(); err != nil {
		skipReason = err.Error()
	}
	code := m.Run()

	if server != nil {
		server.Close()
	}
	if db != nil {
		db.Close()
	}
	os.Exit(code)
}

func setup() error {
	dbURL, err := testDatabaseURL()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("invalid test database URL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("test database unavailable (create it with: sudo -u postgres createdb --owner=aryan aryan_db_test): %w", err)
	}

	var dbName string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&dbName); err != nil {
		pool.Close()
		return err
	}
	if !strings.HasSuffix(dbName, "_test") {
		pool.Close()
		return fmt.Errorf("refusing to run: database %q does not end with _test", dbName)
	}

	if err := resetSchema(ctx, pool); err != nil {
		pool.Close()
		return err
	}
	db = pool

	customerRepo := repository.NewCustomerRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	authSvc, err := service.NewAuthService(userRepo, testJWTSecret, time.Hour)
	if err != nil {
		return err
	}

	router := routes.New(routes.Handlers{
		Health:    handler.NewHealthHandler(pool),
		Auth:      handler.NewAuthHandler(authSvc),
		Customers: handler.NewCustomerHandler(service.NewCustomerService(customerRepo)),
		Orders:    handler.NewOrderHandler(service.NewOrderService(orderRepo, customerRepo)),
		Users:     handler.NewUserHandler(service.NewUserService(userRepo)),
	}, authSvc, routes.Options{EnableSwagger: true}) // sem rate limit nos testes
	server = httptest.NewServer(router)
	return nil
}

// testDatabaseURL devolve TEST_DATABASE_URL ou deriva o endereço do .env.
func testDatabaseURL() (string, error) {
	if u := os.Getenv("TEST_DATABASE_URL"); u != "" {
		return u, nil
	}

	env, err := godotenv.Read("../.env")
	if err != nil || env["DATABASE_URL"] == "" {
		return "", fmt.Errorf("set TEST_DATABASE_URL or DATABASE_URL in .env to run integration tests")
	}

	u, err := url.Parse(env["DATABASE_URL"])
	if err != nil {
		return "", fmt.Errorf("parsing DATABASE_URL: %w", err)
	}
	u.Path = "/" + strings.TrimPrefix(u.Path, "/") + "_test"
	return u.String(), nil
}

// resetSchema apaga tudo e aplica as migrations .up.sql em ordem, para
// testar exatamente o schema que vai para produção.
func resetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		return fmt.Errorf("resetting schema: %w", err)
	}

	files, err := filepath.Glob("../migrations/*.up.sql")
	if err != nil || len(files) == 0 {
		return fmt.Errorf("no migrations found in ../migrations")
	}
	sort.Strings(files)

	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("applying %s: %w", filepath.Base(f), err)
		}
	}
	return nil
}

// requireDB pula o teste se o banco de teste não estiver disponível e
// limpa as tabelas para cada teste começar do zero.
func requireDB(t *testing.T) {
	t.Helper()
	if skipReason != "" {
		t.Skip("integration tests skipped: " + skipReason)
	}
	if _, err := db.Exec(context.Background(), "TRUNCATE orders, customers, users"); err != nil {
		t.Fatalf("truncating tables: %v", err)
	}
}
