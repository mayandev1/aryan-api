// Package middleware contém middlewares HTTP próprios da aplicação.
package middleware

import (
	"context"
	"net/http"
	"strings"
)

// TokenValidator valida um token e devolve o ID do usuário.
type TokenValidator interface {
	ValidateToken(token string) (userID string, err error)
}

type contextKey struct{}

var userIDKey = contextKey{}

// Authenticate exige um header "Authorization: Bearer <token>" válido.
// Sem ele, responde 401 e não chama o próximo handler.
func Authenticate(validator TokenValidator) func(http.Handler) http.Handler {
	return auth(validator, true)
}

// OptionalAuthenticate aceita requisições sem o header Authorization (o
// handler decide o que elas podem fazer). Se o header vier, ele precisa ser
// válido: um token inválido nunca é tratado como "sem login".
func OptionalAuthenticate(validator TokenValidator) func(http.Handler) http.Handler {
	return auth(validator, false)
}

func auth(validator TokenValidator, required bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" && !required {
				next.ServeHTTP(w, r)
				return
			}

			scheme, token, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				unauthorized(w, "missing or malformed Authorization header")
				return
			}

			userID, err := validator.ValidateToken(strings.TrimSpace(token))
			if err != nil {
				unauthorized(w, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext devolve o ID do usuário autenticado na requisição.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok
}

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="aryan-api"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	// msg é sempre uma das constantes acima (sem aspas), então é seguro
	// montar o JSON à mão.
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}` + "\n"))
}
