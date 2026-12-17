package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mayandev1/aryan-api/internal/model"
)

// fakeValidator aceita apenas o token "good" e devolve o usuário "user-1"
// do setor SALES. O token "db-down" simula uma falha do banco.
type fakeValidator struct {
	received string
}

func (f *fakeValidator) ValidateToken(_ context.Context, token string) (model.Principal, error) {
	f.received = token
	switch token {
	case "good":
		return model.Principal{UserID: "user-1", Role: model.RoleSales}, nil
	case "db-down":
		return model.Principal{}, errors.New("connection refused")
	}
	return model.Principal{}, model.ErrInvalidToken
}

func TestAuthenticate(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic dXNlcjpwYXNz", http.StatusUnauthorized},
		{"bearer without token", "Bearer ", http.StatusUnauthorized},
		{"only the word bearer", "Bearer", http.StatusUnauthorized},
		{"invalid token", "Bearer bad", http.StatusUnauthorized},
		{"valid token", "Bearer good", http.StatusOK},
		{"scheme is case-insensitive", "bearer good", http.StatusOK},
		// Falha interna não pode virar "token inválido" nem deixar passar.
		{"validator failure", "Bearer db-down", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				called    bool
				gotUserID string
			)
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				p, _ := PrincipalFromContext(r.Context())
				gotUserID = p.UserID
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/customers", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()

			Authenticate(&fakeValidator{})(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK && called {
				t.Error("next handler must not run without a valid token")
			}
			if tt.wantStatus == http.StatusUnauthorized {
				if called {
					t.Error("next handler must not run without a valid token")
				}
				if rec.Header().Get("WWW-Authenticate") == "" {
					t.Error("401 response must include WWW-Authenticate header")
				}
			} else if tt.wantStatus == http.StatusOK && gotUserID != "user-1" {
				t.Errorf("user ID in context = %q, want user-1", gotUserID)
			}
		})
	}
}

func TestPrincipalFromContextWithoutUser(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if p, ok := PrincipalFromContext(req.Context()); ok || p != (model.Principal{}) {
		t.Errorf("got (%+v, %v), want empty and false", p, ok)
	}
}

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name       string
		principal  *model.Principal
		wantStatus int
	}{
		{"allowed role", &model.Principal{UserID: "u", Role: model.RoleSales}, http.StatusOK},
		{"other allowed role", &model.Principal{UserID: "u", Role: model.RoleAdmin}, http.StatusOK},
		{"role not allowed", &model.Principal{UserID: "u", Role: model.RoleFinance}, http.StatusForbidden},
		{"without authentication", nil, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodPost, "/customers", nil)
			if tt.principal != nil {
				req = req.WithContext(context.WithValue(req.Context(), principalKey, *tt.principal))
			}
			rec := httptest.NewRecorder()
			RequireRole(model.RoleAdmin, model.RoleSales)(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if called != (tt.wantStatus == http.StatusOK) {
				t.Errorf("next called = %v, want %v", called, tt.wantStatus == http.StatusOK)
			}
			if tt.wantStatus == http.StatusForbidden && rec.Body.String() != `{"error":"`+model.ErrForbidden.Error()+`"}`+"\n" {
				t.Errorf("body = %q", rec.Body.String())
			}
		})
	}
}

func TestOptionalAuthenticate(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantUser   string
	}{
		{"no header passes without user", "", http.StatusOK, ""},
		{"valid token passes with user", "Bearer good", http.StatusOK, "user-1"},
		// Token inválido nunca vira "sem login".
		{"invalid token is rejected", "Bearer bad", http.StatusUnauthorized, ""},
		{"malformed header is rejected", "Token good", http.StatusUnauthorized, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUser string
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p, _ := PrincipalFromContext(r.Context())
				gotUser = p.UserID
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodPost, "/auth/register", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			OptionalAuthenticate(&fakeValidator{})(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if gotUser != tt.wantUser {
				t.Errorf("user = %q, want %q", gotUser, tt.wantUser)
			}
		})
	}
}
