package tests

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
)

func TestOrderLifecycle(t *testing.T) {
	requireDB(t)
	token := login(t)
	customerID := createCustomer(t, token, "Ana", "ana@example.com")

	// Criar: começa PENDING
	r := call(t, http.MethodPost, "/orders", token, map[string]any{
		"customer_id": customerID, "description": "Notebook", "total_amount": 3499.90,
	})
	expect(t, r, http.StatusCreated)
	orderID := r.str("id")
	if r.str("status") != "PENDING" {
		t.Errorf("status = %q, want PENDING", r.str("status"))
	}

	// Editar enquanto PENDING
	r = call(t, http.MethodPut, "/orders/"+orderID, token, map[string]any{"description": "Notebook + mouse", "total_amount": 3599})
	expect(t, r, http.StatusOK)

	// Pedidos do cliente
	r = call(t, http.MethodGet, "/customers/"+customerID+"/orders", token, nil)
	expect(t, r, http.StatusOK)
	if n := len(r.body["data"].([]any)); n != 1 {
		t.Errorf("customer has %d orders, want 1", n)
	}

	// Fluxo completo de status
	for _, status := range []string{"CONFIRMED", "PROCESSING", "SHIPPED", "DELIVERED"} {
		r = call(t, http.MethodPatch, "/orders/"+orderID+"/status", token, map[string]string{"status": status})
		expect(t, r, http.StatusOK)
		if r.str("status") != status {
			t.Fatalf("status = %q, want %q", r.str("status"), status)
		}
	}

	// Pedido entregue: não edita, não cancela
	expect(t, call(t, http.MethodPut, "/orders/"+orderID, token, map[string]any{"description": "X", "total_amount": 1}), http.StatusConflict)
	expect(t, call(t, http.MethodPost, "/orders/"+orderID+"/cancel", token, nil), http.StatusConflict)

	// Cliente com pedidos não pode ser excluído (ON DELETE RESTRICT)
	expect(t, call(t, http.MethodDelete, "/customers/"+customerID, token, nil), http.StatusConflict)
}

func TestOrderRules(t *testing.T) {
	requireDB(t)
	token := login(t)
	customerID := createCustomer(t, token, "Ana", "ana@example.com")

	t.Run("cannot skip steps", func(t *testing.T) {
		id := createOrder(t, token, customerID, 10)
		expect(t, call(t, http.MethodPatch, "/orders/"+id+"/status", token, map[string]string{"status": "SHIPPED"}), http.StatusConflict)
	})

	t.Run("unknown status", func(t *testing.T) {
		id := createOrder(t, token, customerID, 10)
		expect(t, call(t, http.MethodPatch, "/orders/"+id+"/status", token, map[string]string{"status": "LOST"}), http.StatusUnprocessableEntity)
	})

	t.Run("cancel pending, then nothing else", func(t *testing.T) {
		id := createOrder(t, token, customerID, 10)
		r := call(t, http.MethodPost, "/orders/"+id+"/cancel", token, nil)
		expect(t, r, http.StatusOK)
		if r.str("status") != "CANCELLED" {
			t.Errorf("status = %q, want CANCELLED", r.str("status"))
		}
		expect(t, call(t, http.MethodPost, "/orders/"+id+"/cancel", token, nil), http.StatusConflict)
		expect(t, call(t, http.MethodPatch, "/orders/"+id+"/status", token, map[string]string{"status": "CONFIRMED"}), http.StatusConflict)
	})

	t.Run("confirmed order is not editable", func(t *testing.T) {
		id := createOrder(t, token, customerID, 10)
		expect(t, call(t, http.MethodPatch, "/orders/"+id+"/status", token, map[string]string{"status": "CONFIRMED"}), http.StatusOK)
		expect(t, call(t, http.MethodPut, "/orders/"+id, token, map[string]any{"description": "X", "total_amount": 1}), http.StatusConflict)
	})

	t.Run("customer must exist", func(t *testing.T) {
		r := call(t, http.MethodPost, "/orders", token, map[string]any{
			"customer_id": "00000000-0000-0000-0000-000000000000", "description": "X", "total_amount": 1,
		})
		expect(t, r, http.StatusUnprocessableEntity)
	})

	t.Run("orders of unknown customer", func(t *testing.T) {
		expect(t, call(t, http.MethodGet, "/customers/00000000-0000-0000-0000-000000000000/orders", token, nil), http.StatusNotFound)
	})
}

// TestMoneyPrecision garante que valores decimais voltam exatamente iguais,
// sem os erros de arredondamento de float (ex.: 0.1 + 0.2).
func TestMoneyPrecision(t *testing.T) {
	requireDB(t)
	token := login(t)
	customerID := createCustomer(t, token, "Ana", "ana@example.com")

	tests := map[string]string{
		"0.1":           "0.10",
		"0.2":           "0.20",
		"99.9":          "99.90",
		"3499.90":       "3499.90",
		"1234567890.99": "1234567890.99",
		"0":             "0.00",
	}

	for sent, want := range tests {
		t.Run(sent, func(t *testing.T) {
			id := createOrder(t, token, customerID, json.Number(sent))
			r := call(t, http.MethodGet, "/orders/"+id, token, nil)
			expect(t, r, http.StatusOK)
			if got := r.body["total_amount"].(json.Number).String(); got != want {
				t.Errorf("total_amount = %s, want %s", got, want)
			}
		})
	}
}

// TestConcurrentStatusUpdate dispara várias mudanças de status ao mesmo
// tempo: exatamente uma deve vencer, as outras recebem 409.
func TestConcurrentStatusUpdate(t *testing.T) {
	requireDB(t)
	token := login(t)
	customerID := createCustomer(t, token, "Ana", "ana@example.com")
	orderID := createOrder(t, token, customerID, 10)

	const workers = 20
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		statuses = map[int]int{}
	)
	start := make(chan struct{})

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // todas as goroutines partem juntas
			r := call(t, http.MethodPatch, "/orders/"+orderID+"/status", token, map[string]string{"status": "CONFIRMED"})
			mu.Lock()
			statuses[r.status]++
			mu.Unlock()
		}()
	}
	close(start)
	wg.Wait()

	if statuses[http.StatusOK] != 1 || statuses[http.StatusConflict] != workers-1 {
		t.Errorf("statuses = %v, want exactly 1x200 and %dx409", statuses, workers-1)
	}
}
