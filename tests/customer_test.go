package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestCustomerCRUD(t *testing.T) {
	requireDB(t)
	token := login(t)

	// Criar
	r := call(t, http.MethodPost, "/customers", token, map[string]any{
		"name": " Ana Souza ", "email": "Ana@Example.com", "phone": "+55 11 91234-5678",
	})
	expect(t, r, http.StatusCreated)
	id := r.str("id")
	if r.str("name") != "Ana Souza" || r.str("email") != "ana@example.com" {
		t.Errorf("not normalized: %s", r.raw)
	}

	// Buscar
	r = call(t, http.MethodGet, "/customers/"+id, token, nil)
	expect(t, r, http.StatusOK)
	if r.str("id") != id {
		t.Errorf("id = %q, want %q", r.str("id"), id)
	}

	// Duplicado (maiúsculas não importam)
	dup := map[string]string{"name": "Outra", "email": "ANA@example.com"}
	expect(t, call(t, http.MethodPost, "/customers", token, dup), http.StatusConflict)

	// Atualizar
	r = call(t, http.MethodPut, "/customers/"+id, token, map[string]any{
		"name": "Ana Lima", "email": "ana.lima@example.com", "phone": nil,
	})
	expect(t, r, http.StatusOK)
	if r.str("name") != "Ana Lima" || r.body["phone"] != nil {
		t.Errorf("update not applied: %s", r.raw)
	}

	// Atualizar para o e-mail de outro cliente
	createCustomer(t, token, "Bruno", "bruno@example.com")
	clash := map[string]string{"name": "Ana", "email": "bruno@example.com"}
	expect(t, call(t, http.MethodPut, "/customers/"+id, token, clash), http.StatusConflict)

	// Excluir
	expect(t, call(t, http.MethodDelete, "/customers/"+id, token, nil), http.StatusNoContent)
	expect(t, call(t, http.MethodGet, "/customers/"+id, token, nil), http.StatusNotFound)
	expect(t, call(t, http.MethodDelete, "/customers/"+id, token, nil), http.StatusNotFound)
}

func TestCustomerInvalidRequests(t *testing.T) {
	requireDB(t)
	token := login(t)

	expect(t, call(t, http.MethodGet, "/customers/abc", token, nil), http.StatusBadRequest)
	expect(t, call(t, http.MethodGet, "/customers/00000000-0000-0000-0000-000000000000", token, nil), http.StatusNotFound)
	expect(t, call(t, http.MethodPost, "/customers", token, map[string]any{"name": "", "email": "x"}), http.StatusUnprocessableEntity)
	expect(t, call(t, http.MethodPost, "/customers", token, map[string]any{"name": "X", "email": "x@x.com", "admin": true}), http.StatusBadRequest)
	expect(t, call(t, http.MethodGet, "/customers?limit=0", token, nil), http.StatusBadRequest)
}

func TestCustomerPagination(t *testing.T) {
	requireDB(t)
	token := login(t)

	for i := range 5 {
		createCustomer(t, token, fmt.Sprintf("Cliente %d", i), fmt.Sprintf("c%d@example.com", i))
	}

	seen := map[string]bool{}
	for offset := 0; offset < 6; offset += 2 {
		r := call(t, http.MethodGet, fmt.Sprintf("/customers?limit=2&offset=%d", offset), token, nil)
		expect(t, r, http.StatusOK)
		for _, item := range r.body["data"].([]any) {
			id := item.(map[string]any)["id"].(string)
			if seen[id] {
				t.Errorf("customer %s returned in more than one page", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 5 {
		t.Errorf("pages returned %d distinct customers, want 5", len(seen))
	}

	// Lista vazia vem como [] e não como null.
	r := call(t, http.MethodGet, "/customers?offset=100", token, nil)
	expect(t, r, http.StatusOK)
	if data, ok := r.body["data"].([]any); !ok || len(data) != 0 {
		t.Errorf("data = %v, want empty array", r.body["data"])
	}
}
