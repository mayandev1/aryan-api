package tests

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func TestAuthFlow(t *testing.T) {
	requireDB(t)

	register := map[string]string{"name": "Maria", "email": "Maria@Example.com", "password": "senha-forte-123"}

	r := call(t, http.MethodPost, "/auth/register", "", register)
	expect(t, r, http.StatusCreated)
	if r.str("email") != "maria@example.com" {
		t.Errorf("email = %q, want normalized", r.str("email"))
	}
	if strings.Contains(r.raw, "password") {
		t.Errorf("response must not expose the password or its hash: %s", r.raw)
	}

	// O banco guarda um hash bcrypt, nunca a senha.
	var hash string
	if err := db.QueryRow(context.Background(), "SELECT password_hash FROM users").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$2a$") || strings.Contains(hash, "senha-forte-123") {
		t.Errorf("password_hash does not look like a bcrypt hash: %q", hash)
	}

	maria := call(t, http.MethodPost, "/auth/login", "", map[string]string{"email": "maria@example.com", "password": "senha-forte-123"})
	expect(t, maria, http.StatusOK)
	mariaToken := maria.str("access_token")

	t.Run("registration requires login once a user exists", func(t *testing.T) {
		other := map[string]string{"name": "João", "email": "joao@example.com", "password": "senha-forte-123", "role": "SALES"}
		expect(t, call(t, http.MethodPost, "/auth/register", "", other), http.StatusUnauthorized)
		expect(t, call(t, http.MethodPost, "/auth/register", "token-invalido", other), http.StatusUnauthorized)
		expect(t, call(t, http.MethodPost, "/auth/register", mariaToken, other), http.StatusCreated)
	})

	t.Run("duplicate email ignores case", func(t *testing.T) {
		dup := map[string]string{"name": "M2", "email": "MARIA@example.com", "password": "senha-forte-123", "role": "SALES"}
		expect(t, call(t, http.MethodPost, "/auth/register", mariaToken, dup), http.StatusConflict)
	})

	t.Run("wrong password and unknown email get the same answer", func(t *testing.T) {
		wrong := call(t, http.MethodPost, "/auth/login", "", map[string]string{"email": "maria@example.com", "password": "errada-123"})
		unknown := call(t, http.MethodPost, "/auth/login", "", map[string]string{"email": "x@example.com", "password": "errada-123"})
		expect(t, wrong, http.StatusUnauthorized)
		expect(t, unknown, http.StatusUnauthorized)
		if wrong.raw != unknown.raw {
			t.Errorf("responses differ: %q vs %q", wrong.raw, unknown.raw)
		}
	})

	t.Run("protected routes", func(t *testing.T) {
		login := call(t, http.MethodPost, "/auth/login", "", map[string]string{"email": "maria@example.com", "password": "senha-forte-123"})
		expect(t, login, http.StatusOK)
		token := login.str("access_token")

		for _, path := range []string{"/customers", "/orders"} {
			expect(t, call(t, http.MethodGet, path, "", nil), http.StatusUnauthorized)
			expect(t, call(t, http.MethodGet, path, "not-a-token", nil), http.StatusUnauthorized)
			expect(t, call(t, http.MethodGet, path, token, nil), http.StatusOK)
		}
	})

	t.Run("public routes", func(t *testing.T) {
		expect(t, call(t, http.MethodGet, "/health", "", nil), http.StatusOK)
	})
}

// TestConcurrentFirstRegistration dispara vários cadastros sem login ao
// mesmo tempo num sistema vazio: só um pode virar o "primeiro usuário".
func TestConcurrentFirstRegistration(t *testing.T) {
	requireDB(t)

	const workers = 10
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		statuses = map[int]int{}
	)
	start := make(chan struct{})

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			r := call(t, http.MethodPost, "/auth/register", "", map[string]string{
				"name": "U", "email": fmt.Sprintf("user%d@example.com", i), "password": "senha-forte-123",
			})
			mu.Lock()
			statuses[r.status]++
			mu.Unlock()
		}()
	}
	close(start)
	wg.Wait()

	var users int
	if err := db.QueryRow(context.Background(), "SELECT count(*) FROM users").Scan(&users); err != nil {
		t.Fatal(err)
	}
	if users != 1 || statuses[http.StatusCreated] != 1 || statuses[http.StatusUnauthorized] != workers-1 {
		t.Errorf("users = %d, statuses = %v; want 1 user, 1x201 and %dx401", users, statuses, workers-1)
	}
}
