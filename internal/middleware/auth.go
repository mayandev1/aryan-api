// Package middleware contém middlewares HTTP próprios da aplicação.
package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/mayandev1/aryan-api/internal/model"
)

// TokenValidator valida um token e devolve o usuário autenticado e seu setor.
// Deve devolver model.ErrInvalidToken para tokens inválidos; qualquer outro
// erro é tratado como falha interna (por exemplo, banco indisponível).
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (model.Principal, error)
}

type contextKey struct{}

var principalKey = contextKey{}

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

			principal, err := validator.ValidateToken(r.Context(), strings.TrimSpace(token))
			switch {
			case errors.Is(err, model.ErrInvalidToken):
				unauthorized(w, "invalid or expired token")
				return
			case err != nil:
				slog.Error("validating token", "err", err, "method", r.Method, "path", r.URL.Path)
				writeJSONError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			ctx := context.WithValue(r.Context(), principalKey, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole deixa passar só usuários de um dos setores informados; os
// demais recebem 403. Deve ser usado depois de Authenticate.
func RequireRole(roles ...model.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFromContext(r.Context())
			if !ok {
				unauthorized(w, "missing or malformed Authorization header")
				return
			}
			if !slices.Contains(roles, principal.Role) {
				writeJSONError(w, http.StatusForbidden, model.ErrForbidden.Error())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// PrincipalFromContext devolve o usuário autenticado na requisição.
func PrincipalFromContext(ctx context.Context) (model.Principal, bool) {
	p, ok := ctx.Value(principalKey).(model.Principal)
	return p, ok
}

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="aryan-api"`)
	writeJSONError(w, http.StatusUnauthorized, msg)
}

// writeJSONError responde {"error": msg}. msg é sempre uma constante deste
// pacote ou de model (sem aspas), então é seguro montar o JSON à mão.
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}` + "\n"))
}
