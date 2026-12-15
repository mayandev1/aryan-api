package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// response guarda o status e o corpo de uma chamada à API.
type response struct {
	status int
	body   map[string]any
	raw    string
}

// str devolve um campo de texto do corpo JSON.
func (r response) str(key string) string {
	s, _ := r.body[key].(string)
	return s
}

// call faz uma requisição à API de teste. body pode ser nil.
func call(t *testing.T, method, path, token string, body any) response {
	t.Helper()

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, server.URL+path, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	out := response{status: res.StatusCode, raw: string(raw)}
	if len(raw) > 0 {
		// UseNumber mantém valores como 3499.90 exatamente como vieram.
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		_ = dec.Decode(&out.body)
	}
	return out
}

// expect falha o teste se o status não for o esperado.
func expect(t *testing.T, r response, status int) {
	t.Helper()
	if r.status != status {
		t.Fatalf("status = %d, want %d; body: %s", r.status, status, r.raw)
	}
}

// login cadastra um usuário e devolve um token válido.
func login(t *testing.T) string {
	t.Helper()
	creds := map[string]string{"email": "tester@example.com", "password": "senha-forte-123"}
	expect(t, call(t, http.MethodPost, "/auth/register", "", map[string]string{
		"name": "Tester", "email": creds["email"], "password": creds["password"],
	}), http.StatusCreated)

	r := call(t, http.MethodPost, "/auth/login", "", creds)
	expect(t, r, http.StatusOK)
	return r.str("access_token")
}

// createCustomer cria um cliente e devolve o ID.
func createCustomer(t *testing.T, token, name, email string) string {
	t.Helper()
	r := call(t, http.MethodPost, "/customers", token, map[string]string{"name": name, "email": email})
	expect(t, r, http.StatusCreated)
	return r.str("id")
}

// createOrder cria um pedido e devolve o ID.
func createOrder(t *testing.T, token, customerID string, amount any) string {
	t.Helper()
	r := call(t, http.MethodPost, "/orders", token, map[string]any{
		"customer_id": customerID, "description": "Pedido de teste", "total_amount": amount,
	})
	expect(t, r, http.StatusCreated)
	return r.str("id")
}
