package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mayandev1/aryan-api/internal/model"
)

// fakeOrderRepo guarda pedidos em memória. As atualizações respeitam o
// status esperado, como o UPDATE ... WHERE status = $x do repositório real.
type fakeOrderRepo struct {
	orders map[string]model.Order
	// failNextWrite simula outra requisição mudando o pedido entre a
	// leitura e a escrita.
	failNextWrite bool
	writes        int
}

func newFakeOrderRepo(orders ...model.Order) *fakeOrderRepo {
	f := &fakeOrderRepo{orders: map[string]model.Order{}}
	for _, o := range orders {
		f.orders[o.ID] = o
	}
	return f
}

func (f *fakeOrderRepo) Create(_ context.Context, in model.CreateOrderInput) (model.Order, error) {
	f.writes++
	o := model.Order{ID: "new", CustomerID: in.CustomerID, Description: in.Description,
		Status: model.OrderStatusPending, TotalAmount: in.TotalAmount}
	f.orders[o.ID] = o
	return o, nil
}

func (f *fakeOrderRepo) List(context.Context, int, int) ([]model.Order, error) { return nil, nil }

func (f *fakeOrderRepo) ListByCustomer(context.Context, string, int, int) ([]model.Order, error) {
	return []model.Order{}, nil
}

func (f *fakeOrderRepo) GetByID(_ context.Context, id string) (model.Order, error) {
	o, ok := f.orders[id]
	if !ok {
		return model.Order{}, model.ErrNotFound
	}
	return o, nil
}

func (f *fakeOrderRepo) Update(_ context.Context, id string, expected model.OrderStatus, in model.UpdateOrderInput) (model.Order, error) {
	f.writes++
	o, ok := f.orders[id]
	if !ok || o.Status != expected || f.failNextWrite {
		return model.Order{}, model.ErrNotFound
	}
	o.Description, o.TotalAmount = in.Description, in.TotalAmount
	f.orders[id] = o
	return o, nil
}

func (f *fakeOrderRepo) UpdateStatus(_ context.Context, id string, from, to model.OrderStatus) (model.Order, error) {
	f.writes++
	o, ok := f.orders[id]
	if !ok || o.Status != from || f.failNextWrite {
		return model.Order{}, model.ErrNotFound
	}
	o.Status = to
	f.orders[id] = o
	return o, nil
}

const validUUID = "3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60"

var allStatuses = []model.OrderStatus{
	model.OrderStatusPending, model.OrderStatusConfirmed, model.OrderStatusProcessing,
	model.OrderStatusShipped, model.OrderStatusDelivered, model.OrderStatusCancelled,
}

func TestOrderCreateValidAmounts(t *testing.T) {
	for _, amount := range []string{"0", "0.1", "10", "99.90", "1234567890.99"} {
		t.Run(amount, func(t *testing.T) {
			svc := NewOrderService(newFakeOrderRepo(), &fakeCustomerRepo{})
			_, err := svc.Create(context.Background(), model.CreateOrderInput{
				CustomerID: validUUID, Description: "Item", TotalAmount: json.Number(amount),
			})
			if err != nil {
				t.Fatalf("amount %s: unexpected error %v", amount, err)
			}
		})
	}
}

func TestOrderCreateValidation(t *testing.T) {
	tests := []struct {
		name      string
		in        model.CreateOrderInput
		wantField string
	}{
		{"invalid customer id", model.CreateOrderInput{CustomerID: "abc", Description: "X", TotalAmount: "1"}, "customer_id"},
		{"blank description", model.CreateOrderInput{CustomerID: validUUID, Description: "  ", TotalAmount: "1"}, "description"},
		{"description too long", model.CreateOrderInput{CustomerID: validUUID, Description: strings.Repeat("a", 256), TotalAmount: "1"}, "description"},
		{"missing amount", model.CreateOrderInput{CustomerID: validUUID, Description: "X"}, "total_amount"},
		{"negative amount", model.CreateOrderInput{CustomerID: validUUID, Description: "X", TotalAmount: "-1"}, "total_amount"},
		{"three decimals", model.CreateOrderInput{CustomerID: validUUID, Description: "X", TotalAmount: "1.999"}, "total_amount"},
		{"scientific notation", model.CreateOrderInput{CustomerID: validUUID, Description: "X", TotalAmount: "1e3"}, "total_amount"},
		{"too many integer digits", model.CreateOrderInput{CustomerID: validUUID, Description: "X", TotalAmount: "12345678901"}, "total_amount"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeOrderRepo()
			svc := NewOrderService(repo, &fakeCustomerRepo{})

			_, err := svc.Create(context.Background(), tt.in)

			var valErr *model.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("err = %v, want *model.ValidationError", err)
			}
			if _, ok := valErr.Fields[tt.wantField]; !ok {
				t.Errorf("fields = %v, want error on %q", valErr.Fields, tt.wantField)
			}
			if repo.writes != 0 {
				t.Error("repository must not be called when validation fails")
			}
		})
	}
}

// TestCanTransition confere todas as 36 combinações de status.
func TestCanTransition(t *testing.T) {
	allowed := map[string]bool{
		"PENDING->CONFIRMED":    true,
		"PENDING->CANCELLED":    true,
		"CONFIRMED->PROCESSING": true,
		"CONFIRMED->CANCELLED":  true,
		"PROCESSING->SHIPPED":   true,
		"PROCESSING->CANCELLED": true,
		"SHIPPED->DELIVERED":    true,
	}

	for _, from := range allStatuses {
		for _, to := range allStatuses {
			key := fmt.Sprintf("%s->%s", from, to)
			if got := canTransition(from, to); got != allowed[key] {
				t.Errorf("canTransition(%s) = %v, want %v", key, got, allowed[key])
			}
		}
	}
}

func TestOrderUpdateStatus(t *testing.T) {
	order := model.Order{ID: "o1", Status: model.OrderStatusPending}

	t.Run("allowed transition", func(t *testing.T) {
		svc := NewOrderService(newFakeOrderRepo(order), &fakeCustomerRepo{})
		got, err := svc.UpdateStatus(context.Background(), "o1", model.OrderStatusConfirmed, model.RoleAdmin)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != model.OrderStatusConfirmed {
			t.Errorf("status = %s, want CONFIRMED", got.Status)
		}
	})

	t.Run("forbidden transition", func(t *testing.T) {
		repo := newFakeOrderRepo(order)
		svc := NewOrderService(repo, &fakeCustomerRepo{})
		_, err := svc.UpdateStatus(context.Background(), "o1", model.OrderStatusShipped, model.RoleAdmin)

		var trErr *model.StatusTransitionError
		if !errors.As(err, &trErr) {
			t.Fatalf("err = %v, want *model.StatusTransitionError", err)
		}
		if trErr.From != model.OrderStatusPending || trErr.To != model.OrderStatusShipped {
			t.Errorf("transition = %s->%s, want PENDING->SHIPPED", trErr.From, trErr.To)
		}
		if repo.writes != 0 {
			t.Error("repository must not be written on a forbidden transition")
		}
	})

	t.Run("unknown status", func(t *testing.T) {
		svc := NewOrderService(newFakeOrderRepo(order), &fakeCustomerRepo{})
		_, err := svc.UpdateStatus(context.Background(), "o1", "LOST", model.RoleAdmin)

		var valErr *model.ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("err = %v, want *model.ValidationError", err)
		}
	})

	t.Run("order not found", func(t *testing.T) {
		svc := NewOrderService(newFakeOrderRepo(), &fakeCustomerRepo{})
		_, err := svc.UpdateStatus(context.Background(), "missing", model.OrderStatusConfirmed, model.RoleAdmin)
		if !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})

	t.Run("concurrent change", func(t *testing.T) {
		repo := newFakeOrderRepo(order)
		repo.failNextWrite = true
		svc := NewOrderService(repo, &fakeCustomerRepo{})
		_, err := svc.UpdateStatus(context.Background(), "o1", model.OrderStatusConfirmed, model.RoleAdmin)
		if !errors.Is(err, model.ErrConcurrentUpdate) {
			t.Fatalf("err = %v, want ErrConcurrentUpdate", err)
		}
	})
}

func TestOrderCancel(t *testing.T) {
	cancellable := map[model.OrderStatus]bool{
		model.OrderStatusPending:    true,
		model.OrderStatusConfirmed:  true,
		model.OrderStatusProcessing: true,
	}

	for _, status := range allStatuses {
		t.Run(string(status), func(t *testing.T) {
			repo := newFakeOrderRepo(model.Order{ID: "o1", Status: status})
			svc := NewOrderService(repo, &fakeCustomerRepo{})

			_, err := svc.Cancel(context.Background(), "o1", model.RoleAdmin)
			if cancellable[status] && err != nil {
				t.Errorf("cancel from %s: unexpected error %v", status, err)
			}
			if !cancellable[status] && err == nil {
				t.Errorf("cancel from %s: expected error", status)
			}
		})
	}
}

func TestOrderUpdate(t *testing.T) {
	in := model.UpdateOrderInput{Description: " Novo ", TotalAmount: "20.50"}

	t.Run("pending order is editable", func(t *testing.T) {
		repo := newFakeOrderRepo(model.Order{ID: "o1", Status: model.OrderStatusPending})
		svc := NewOrderService(repo, &fakeCustomerRepo{})
		got, err := svc.Update(context.Background(), "o1", in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Description != "Novo" || got.TotalAmount != "20.50" {
			t.Errorf("got %q / %s, want trimmed description and new amount", got.Description, got.TotalAmount)
		}
	})

	for _, status := range allStatuses[1:] {
		t.Run(string(status)+" order is not editable", func(t *testing.T) {
			repo := newFakeOrderRepo(model.Order{ID: "o1", Status: status})
			svc := NewOrderService(repo, &fakeCustomerRepo{})
			_, err := svc.Update(context.Background(), "o1", in)
			if !errors.Is(err, model.ErrOrderNotEditable) {
				t.Fatalf("err = %v, want ErrOrderNotEditable", err)
			}
			if repo.writes != 0 {
				t.Error("repository must not be written")
			}
		})
	}

	t.Run("concurrent change", func(t *testing.T) {
		repo := newFakeOrderRepo(model.Order{ID: "o1", Status: model.OrderStatusPending})
		repo.failNextWrite = true
		svc := NewOrderService(repo, &fakeCustomerRepo{})
		_, err := svc.Update(context.Background(), "o1", in)
		if !errors.Is(err, model.ErrConcurrentUpdate) {
			t.Fatalf("err = %v, want ErrConcurrentUpdate", err)
		}
	})
}

func TestListByCustomerRequiresExistingCustomer(t *testing.T) {
	customers := &fakeCustomerRepo{customers: map[string]model.Customer{"c1": {ID: "c1"}}}
	svc := NewOrderService(newFakeOrderRepo(), customers)

	if _, err := svc.ListByCustomer(context.Background(), "c1", 20, 0); err != nil {
		t.Errorf("existing customer: unexpected error %v", err)
	}
	if _, err := svc.ListByCustomer(context.Background(), "missing", 20, 0); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("missing customer: err = %v, want ErrNotFound", err)
	}
}

func TestOrderStatusRoles(t *testing.T) {
	// Status de partida de onde cada status de destino é alcançável.
	from := map[model.OrderStatus]model.OrderStatus{
		model.OrderStatusConfirmed:  model.OrderStatusPending,
		model.OrderStatusCancelled:  model.OrderStatusPending,
		model.OrderStatusProcessing: model.OrderStatusConfirmed,
		model.OrderStatusShipped:    model.OrderStatusProcessing,
		model.OrderStatusDelivered:  model.OrderStatusShipped,
	}
	sales := []model.OrderStatus{model.OrderStatusConfirmed, model.OrderStatusCancelled}
	logistics := []model.OrderStatus{model.OrderStatusProcessing, model.OrderStatusShipped, model.OrderStatusDelivered}
	allowed := map[model.Role][]model.OrderStatus{
		model.RoleAdmin:     append(slices.Clone(sales), logistics...),
		model.RoleSales:     sales,
		model.RoleLogistics: logistics,
		model.RoleFinance:   nil,
	}

	for role, targets := range allowed {
		for to, start := range from {
			t.Run(string(role)+"->"+string(to), func(t *testing.T) {
				repo := newFakeOrderRepo(model.Order{ID: "o1", Status: start})
				svc := NewOrderService(repo, &fakeCustomerRepo{})

				_, err := svc.UpdateStatus(context.Background(), "o1", to, role)
				if slices.Contains(targets, to) {
					if err != nil {
						t.Errorf("unexpected error: %v", err)
					}
					return
				}
				if !errors.Is(err, model.ErrForbidden) {
					t.Errorf("err = %v, want ErrForbidden", err)
				}
				if repo.writes != 0 {
					t.Error("repository must not be written when the role is not allowed")
				}
			})
		}
	}
}
