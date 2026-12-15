package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// contextWithRoute injeta parâmetros de rota do chi numa requisição de teste.
func contextWithRoute(r *http.Request, rctx *chi.Context) context.Context {
	return context.WithValue(r.Context(), chi.RouteCtxKey, rctx)
}
