package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mayandev1/aryan-api/internal/model"
)

func TestWriteErrorStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"bad request", badRequest("invalid JSON body"), http.StatusBadRequest, "invalid JSON body"},
		{"validation", &model.ValidationError{Fields: map[string]string{"name": "is required"}}, http.StatusUnprocessableEntity, "validation failed"},
		{"transition", &model.StatusTransitionError{From: "SHIPPED", To: "CANCELLED"}, http.StatusConflict, "cannot change order status from SHIPPED to CANCELLED"},
		{"not found", model.ErrNotFound, http.StatusNotFound, "resource not found"},
		// O contexto interno ("getting customer: ...") não pode vazar.
		{"wrapped not found", fmt.Errorf("getting customer: %w", model.ErrNotFound), http.StatusNotFound, "resource not found"},
		{"email exists", model.ErrEmailAlreadyExists, http.StatusConflict, "email already registered"},
		{"customer has orders", model.ErrCustomerHasOrders, http.StatusConflict, "customer has orders and cannot be deleted"},
		{"customer not found", model.ErrCustomerNotFound, http.StatusUnprocessableEntity, "customer not found"},
		{"order not editable", model.ErrOrderNotEditable, http.StatusConflict, "only PENDING orders can be edited"},
		{"concurrent update", model.ErrConcurrentUpdate, http.StatusConflict, "resource was modified by another request, please retry"},
		{"invalid credentials", model.ErrInvalidCredentials, http.StatusUnauthorized, "invalid email or password"},
		// Erros desconhecidos viram 500 sem detalhes.
		{"unknown", errors.New("connection refused to 10.0.0.1"), http.StatusInternalServerError, "internal server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeError(rec, httptest.NewRequest(http.MethodGet, "/", nil), tt.err)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var body ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON body: %v", err)
			}
			if body.Error != tt.wantMsg {
				t.Errorf("error = %q, want %q", body.Error, tt.wantMsg)
			}
		})
	}
}

func TestWriteErrorIncludesValidationFields(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, httptest.NewRequest(http.MethodGet, "/", nil),
		&model.ValidationError{Fields: map[string]string{"email": "must be a valid email address"}})

	var body ErrorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Fields["email"] != "must be a valid email address" {
		t.Errorf("fields = %v, want email error", body.Fields)
	}
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{"valid", `{"name":"Ana"}`, false},
		{"unknown field", `{"name":"Ana","admin":true}`, true},
		{"malformed", `{"name":`, true},
		{"empty body", ``, true},
		{"two objects", `{"name":"a"}{"name":"b"}`, true},
		{"wrong type", `{"name":123}`, true},
		{"too large", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var dst payload
			err := decodeJSON(rec, req, &dst)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			var reqErr *requestError
			if err != nil && !errors.As(err, &reqErr) {
				t.Errorf("err = %T, want *requestError (400)", err)
			}
		})
	}
}

func TestPagination(t *testing.T) {
	tests := []struct {
		query      string
		wantLimit  int
		wantOffset int
		wantErr    bool
	}{
		{"", 20, 0, false},
		{"limit=1&offset=5", 1, 5, false},
		{"limit=100", 100, 0, false},
		{"limit=0", 0, 0, true},
		{"limit=101", 0, 0, true},
		{"limit=abc", 0, 0, true},
		{"offset=-1", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			limit, offset, err := pagination(req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && (limit != tt.wantLimit || offset != tt.wantOffset) {
				t.Errorf("got limit=%d offset=%d, want %d/%d", limit, offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestPathID(t *testing.T) {
	tests := []struct {
		id      string
		want    string
		wantErr bool
	}{
		{"3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60", "3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60", false},
		{"3F1C2A9E-8B7D-4C6E-9F2A-1B2C3D4E5F60", "3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60", false},
		{"abc", "", true},
		{"3f1c2a9e8b7d4c6e9f2a1b2c3d4e5f60", "", true},
		{"' OR 1=1 --", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req = req.WithContext(contextWithRoute(req, rctx))

			got, err := pathID(req, "id")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("id = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeJSONMessages(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	tests := map[string]string{
		``:                          "request body is empty",
		`{"name":`:                  "malformed JSON",
		`{"name" "x"}`:              "malformed JSON",
		`{"name":123}`:              `field "name" has an invalid type`,
		`[1,2]`:                     "request body must be a JSON object",
		`{"name":"a","admin":true}`: `unknown field "admin"`,
	}

	for body, want := range tests {
		t.Run(want, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			err := decodeJSON(httptest.NewRecorder(), req, &payload{})
			if err == nil || err.Error() != want {
				t.Fatalf("err = %v, want %q", err, want)
			}
			// Nomes internos do Go nunca aparecem na resposta.
			if strings.Contains(err.Error(), "payload") || strings.Contains(err.Error(), "Go ") {
				t.Errorf("message leaks internals: %q", err.Error())
			}
		})
	}
}
