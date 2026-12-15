package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mayandev1/aryan-api/internal/model"
)

// fakeCustomerRepo é um repositório em memória que registra o que recebeu.
type fakeCustomerRepo struct {
	created   *model.CustomerInput
	customers map[string]model.Customer
}

func (f *fakeCustomerRepo) Create(_ context.Context, in model.CustomerInput) (model.Customer, error) {
	f.created = &in
	return model.Customer{ID: "new", Name: in.Name, Email: in.Email, Phone: in.Phone}, nil
}

func (f *fakeCustomerRepo) List(context.Context, int, int) ([]model.Customer, error) {
	return nil, nil
}

func (f *fakeCustomerRepo) GetByID(_ context.Context, id string) (model.Customer, error) {
	c, ok := f.customers[id]
	if !ok {
		return model.Customer{}, model.ErrNotFound
	}
	return c, nil
}

func (f *fakeCustomerRepo) Update(_ context.Context, id string, in model.CustomerInput) (model.Customer, error) {
	f.created = &in
	return model.Customer{ID: id, Name: in.Name, Email: in.Email, Phone: in.Phone}, nil
}

func (f *fakeCustomerRepo) Delete(context.Context, string) error { return nil }

func ptr(s string) *string { return &s }

func TestCustomerCreateNormalizesInput(t *testing.T) {
	repo := &fakeCustomerRepo{}
	svc := NewCustomerService(repo)

	_, err := svc.Create(context.Background(), model.CustomerInput{
		Name:  "  Ana Souza  ",
		Email: "  Ana@Example.COM ",
		Phone: ptr("  +55 11 91234-5678 "),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := repo.created
	if got.Name != "Ana Souza" {
		t.Errorf("name = %q, want %q", got.Name, "Ana Souza")
	}
	if got.Email != "ana@example.com" {
		t.Errorf("email = %q, want %q", got.Email, "ana@example.com")
	}
	if got.Phone == nil || *got.Phone != "+55 11 91234-5678" {
		t.Errorf("phone = %v, want trimmed phone", got.Phone)
	}
}

func TestCustomerBlankPhoneBecomesNil(t *testing.T) {
	repo := &fakeCustomerRepo{}
	svc := NewCustomerService(repo)

	if _, err := svc.Create(context.Background(), model.CustomerInput{
		Name: "Ana", Email: "ana@example.com", Phone: ptr("   "),
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.created.Phone != nil {
		t.Errorf("phone = %q, want nil", *repo.created.Phone)
	}
}

func TestCustomerValidation(t *testing.T) {
	valid := model.CustomerInput{Name: "Ana", Email: "ana@example.com"}

	tests := []struct {
		name      string
		modify    func(*model.CustomerInput)
		wantField string
	}{
		{"empty name", func(in *model.CustomerInput) { in.Name = "" }, "name"},
		{"blank name", func(in *model.CustomerInput) { in.Name = "   " }, "name"},
		{"name too long", func(in *model.CustomerInput) { in.Name = strings.Repeat("a", 101) }, "name"},
		{"empty email", func(in *model.CustomerInput) { in.Email = "" }, "email"},
		{"email without @", func(in *model.CustomerInput) { in.Email = "ana.example.com" }, "email"},
		{"email without domain dot", func(in *model.CustomerInput) { in.Email = "ana@localhost" }, "email"},
		{"email with display name", func(in *model.CustomerInput) { in.Email = "Ana <ana@example.com>" }, "email"},
		{"email too long", func(in *model.CustomerInput) { in.Email = strings.Repeat("a", 250) + "@x.com" }, "email"},
		{"phone with letters", func(in *model.CustomerInput) { in.Phone = ptr("abc12345") }, "phone"},
		{"phone too short", func(in *model.CustomerInput) { in.Phone = ptr("1234") }, "phone"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCustomerRepo{}
			svc := NewCustomerService(repo)

			in := valid
			tt.modify(&in)
			_, err := svc.Create(context.Background(), in)

			var valErr *model.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("err = %v, want *model.ValidationError", err)
			}
			if _, ok := valErr.Fields[tt.wantField]; !ok {
				t.Errorf("fields = %v, want error on %q", valErr.Fields, tt.wantField)
			}
			if repo.created != nil {
				t.Error("repository must not be called when validation fails")
			}
		})
	}
}

func TestCustomerValidationReportsAllFields(t *testing.T) {
	svc := NewCustomerService(&fakeCustomerRepo{})

	_, err := svc.Create(context.Background(), model.CustomerInput{Name: "", Email: "x", Phone: ptr("?")})

	var valErr *model.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("err = %v, want *model.ValidationError", err)
	}
	for _, field := range []string{"name", "email", "phone"} {
		if _, ok := valErr.Fields[field]; !ok {
			t.Errorf("missing error for field %q in %v", field, valErr.Fields)
		}
	}
}

func TestCustomerUpdateValidates(t *testing.T) {
	repo := &fakeCustomerRepo{}
	svc := NewCustomerService(repo)

	_, err := svc.Update(context.Background(), "id", model.CustomerInput{Name: "Ana", Email: "invalid"})

	var valErr *model.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("err = %v, want *model.ValidationError", err)
	}
	if repo.created != nil {
		t.Error("repository must not be called when validation fails")
	}
}
