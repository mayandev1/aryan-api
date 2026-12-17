package tests

import (
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

var uniqueSeq atomic.Int64

// unique devolve um texto diferente a cada chamada (para e-mails únicos).
func unique(prefix string) string {
	return fmt.Sprintf("%s%d", prefix, uniqueSeq.Add(1))
}

// registerAs cadastra (com o token de um ADMIN) um usuário do setor
// informado e devolve o ID e o token dele.
func registerAs(t *testing.T, adminToken, role string) (id, token string) {
	t.Helper()
	email := unique(role) + "@example.com"
	r := call(t, http.MethodPost, "/auth/register", adminToken, map[string]string{
		"name": "Usuário " + role, "email": email, "password": "senha-forte-123", "role": role,
	})
	expect(t, r, http.StatusCreated)
	if got := r.str("role"); got != role {
		t.Fatalf("registered role = %q, want %q", got, role)
	}

	l := call(t, http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "senha-forte-123"})
	expect(t, l, http.StatusOK)
	return r.str("id"), l.str("access_token")
}

// orderInStatus cria um pedido e o leva, como ADMIN, até o status pedido.
func orderInStatus(t *testing.T, adminToken, customerID string, path ...string) string {
	t.Helper()
	id := createOrder(t, adminToken, customerID, "10.00")
	for _, status := range path {
		expect(t, call(t, http.MethodPatch, "/orders/"+id+"/status", adminToken, map[string]string{"status": status}), http.StatusOK)
	}
	return id
}

// TestRolePermissions confere, para cada setor, quais endpoints ele pode
// chamar: os permitidos respondem com sucesso, os demais com 403.
func TestRolePermissions(t *testing.T) {
	requireDB(t)
	admin := login(t)
	customer := createCustomer(t, admin, "Cliente Base", "base@example.com")
	order := createOrder(t, admin, customer, "10.00")

	all := []string{"ADMIN", "SALES", "LOGISTICS", "FINANCE"}
	writers := []string{"ADMIN", "SALES"}

	cases := []struct {
		name    string
		allowed []string
		want    int
		// request monta a chamada; recursos alterados são criados na hora,
		// para cada setor testar contra um estado novo.
		request func(t *testing.T) (method, path string, body any)
	}{
		{"list customers", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/customers", nil
		}},
		{"get customer", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/customers/" + customer, nil
		}},
		{"list customer orders", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/customers/" + customer + "/orders", nil
		}},
		{"list orders", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/orders", nil
		}},
		{"get order", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/orders/" + order, nil
		}},
		{"current user", all, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/auth/me", nil
		}},
		{"create customer", writers, http.StatusCreated, func(*testing.T) (string, string, any) {
			return http.MethodPost, "/customers", map[string]string{"name": "Novo", "email": unique("c") + "@example.com"}
		}},
		{"update customer", writers, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodPut, "/customers/" + customer, map[string]string{"name": "Cliente Base", "email": "base@example.com"}
		}},
		{"delete customer", writers, http.StatusNoContent, func(t *testing.T) (string, string, any) {
			return http.MethodDelete, "/customers/" + createCustomer(t, admin, "Apagar", unique("d")+"@example.com"), nil
		}},
		{"create order", writers, http.StatusCreated, func(*testing.T) (string, string, any) {
			return http.MethodPost, "/orders", map[string]any{"customer_id": customer, "description": "Novo", "total_amount": "5.00"}
		}},
		{"update order", writers, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPut, "/orders/" + orderInStatus(t, admin, customer), map[string]any{"description": "Editado", "total_amount": "7.00"}
		}},
		{"cancel order", writers, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPost, "/orders/" + orderInStatus(t, admin, customer) + "/cancel", nil
		}},
		{"confirm order", writers, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPatch, "/orders/" + orderInStatus(t, admin, customer) + "/status", map[string]string{"status": "CONFIRMED"}
		}},
		{"start processing", []string{"ADMIN", "LOGISTICS"}, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPatch, "/orders/" + orderInStatus(t, admin, customer, "CONFIRMED") + "/status", map[string]string{"status": "PROCESSING"}
		}},
		{"ship order", []string{"ADMIN", "LOGISTICS"}, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPatch, "/orders/" + orderInStatus(t, admin, customer, "CONFIRMED", "PROCESSING") + "/status", map[string]string{"status": "SHIPPED"}
		}},
		{"deliver order", []string{"ADMIN", "LOGISTICS"}, http.StatusOK, func(t *testing.T) (string, string, any) {
			return http.MethodPatch, "/orders/" + orderInStatus(t, admin, customer, "CONFIRMED", "PROCESSING", "SHIPPED") + "/status", map[string]string{"status": "DELIVERED"}
		}},
		{"list users", []string{"ADMIN"}, http.StatusOK, func(*testing.T) (string, string, any) {
			return http.MethodGet, "/users", nil
		}},
		{"change a user's role", []string{"ADMIN"}, http.StatusOK, func(t *testing.T) (string, string, any) {
			id, _ := registerAs(t, admin, "SALES")
			return http.MethodPatch, "/users/" + id + "/role", map[string]string{"role": "FINANCE"}
		}},
		{"register user", []string{"ADMIN"}, http.StatusCreated, func(*testing.T) (string, string, any) {
			return http.MethodPost, "/auth/register", map[string]string{
				"name": "Novo", "email": unique("u") + "@example.com", "password": "senha-forte-123", "role": "FINANCE",
			}
		}},
	}

	tokens := map[string]string{"ADMIN": admin}
	for _, role := range all[1:] {
		_, tokens[role] = registerAs(t, admin, role)
	}

	for _, tc := range cases {
		for _, role := range all {
			t.Run(tc.name+"/"+role, func(t *testing.T) {
				method, path, body := tc.request(t)
				want := http.StatusForbidden
				if slices.Contains(tc.allowed, role) {
					want = tc.want
				}
				r := call(t, method, path, tokens[role], body)
				expect(t, r, want)
				if want == http.StatusForbidden && r.str("error") != "forbidden: your role does not allow this action" {
					t.Errorf("403 body = %s", r.raw)
				}
			})
		}
	}
}

// TestRoleChangeTakesEffectImmediately confere que o setor é lido do banco
// a cada requisição: o mesmo token perde o acesso assim que o ADMIN muda o
// setor do usuário, sem novo login.
func TestRoleChangeTakesEffectImmediately(t *testing.T) {
	requireDB(t)
	admin := login(t)
	sellerID, seller := registerAs(t, admin, "SALES")

	newCustomer := func() response {
		return call(t, http.MethodPost, "/customers", seller, map[string]string{"name": "Cliente", "email": unique("c") + "@example.com"})
	}
	expect(t, newCustomer(), http.StatusCreated)

	expect(t, call(t, http.MethodPatch, "/users/"+sellerID+"/role", admin, map[string]string{"role": "FINANCE"}), http.StatusOK)

	expect(t, newCustomer(), http.StatusForbidden)
	me := call(t, http.MethodGet, "/auth/me", seller, nil)
	expect(t, me, http.StatusOK)
	if me.str("role") != "FINANCE" || me.str("id") != sellerID {
		t.Errorf("/auth/me = %s, want the seller now as FINANCE", me.raw)
	}
	if _, leaked := me.body["password_hash"]; leaked {
		t.Error("/auth/me must not expose the password hash")
	}
}

func TestUserManagementRules(t *testing.T) {
	requireDB(t)
	admin := login(t)
	adminID := call(t, http.MethodGet, "/auth/me", admin, nil).str("id")

	t.Run("first user is ADMIN", func(t *testing.T) {
		me := call(t, http.MethodGet, "/auth/me", admin, nil)
		if me.str("role") != "ADMIN" {
			t.Errorf("first user role = %q, want ADMIN", me.str("role"))
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		expect(t, call(t, http.MethodPatch, "/users/"+adminID+"/role", admin, map[string]string{"role": "BOSS"}), http.StatusUnprocessableEntity)
		expect(t, call(t, http.MethodPatch, "/users/nao-e-uuid/role", admin, map[string]string{"role": "SALES"}), http.StatusBadRequest)
		expect(t, call(t, http.MethodPatch, "/users/00000000-0000-4000-8000-000000000000/role", admin, map[string]string{"role": "SALES"}), http.StatusNotFound)
		expect(t, call(t, http.MethodPost, "/auth/register", admin, map[string]string{
			"name": "Sem setor", "email": "semsetor@example.com", "password": "senha-forte-123",
		}), http.StatusUnprocessableEntity)
	})

	t.Run("the last ADMIN cannot be demoted", func(t *testing.T) {
		r := call(t, http.MethodPatch, "/users/"+adminID+"/role", admin, map[string]string{"role": "SALES"})
		expect(t, r, http.StatusConflict)
		if r.str("error") != "cannot change the role of the last ADMIN" {
			t.Errorf("body = %s", r.raw)
		}
	})

	t.Run("list users hides password hashes", func(t *testing.T) {
		r := call(t, http.MethodGet, "/users", admin, nil)
		expect(t, r, http.StatusOK)
		users, _ := r.body["data"].([]any)
		if len(users) == 0 {
			t.Fatalf("no users listed: %s", r.raw)
		}
		for _, u := range users {
			if _, leaked := u.(map[string]any)["password_hash"]; leaked {
				t.Fatal("password hash exposed in /users")
			}
		}
	})
}

// TestConcurrentAdminDemotion: dois ADMINs rebaixando um ao outro ao mesmo
// tempo. Sem o lock no repositório, as duas mudanças poderiam passar e o
// sistema ficaria sem ADMIN; com ele, exatamente uma passa.
func TestConcurrentAdminDemotion(t *testing.T) {
	requireDB(t)
	for round := range 5 {
		requireDB(t)
		first := login(t)
		firstID := call(t, http.MethodGet, "/auth/me", first, nil).str("id")
		secondID, second := registerAs(t, first, "ADMIN")

		var (
			wg      sync.WaitGroup
			start   = make(chan struct{})
			results [2]int
		)
		demote := func(i int, token, targetID string) {
			defer wg.Done()
			<-start
			results[i] = call(t, http.MethodPatch, "/users/"+targetID+"/role", token, map[string]string{"role": "SALES"}).status
		}
		wg.Add(2)
		go demote(0, first, secondID)
		go demote(1, second, firstID)
		close(start)
		wg.Wait()

		var admins int
		if err := db.QueryRow(t.Context(), "SELECT count(*) FROM users WHERE role = 'ADMIN'").Scan(&admins); err != nil {
			t.Fatal(err)
		}
		if admins != 1 {
			t.Fatalf("round %d: %d ADMINs left (results %v), want exactly 1", round, admins, results)
		}
	}
}
