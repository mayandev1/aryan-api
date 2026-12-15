package tests

import (
	"context"
	"net/http"
	"strings"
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

	t.Run("duplicate email ignores case", func(t *testing.T) {
		dup := map[string]string{"name": "M2", "email": "MARIA@example.com", "password": "senha-forte-123"}
		expect(t, call(t, http.MethodPost, "/auth/register", "", dup), http.StatusConflict)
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
