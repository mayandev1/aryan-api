package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mayandev1/aryan-api/internal/model"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// pathID lê um parâmetro de rota e garante que é um UUID válido.
func pathID(r *http.Request, name string) (string, error) {
	id := chi.URLParam(r, name)
	if !model.IsValidUUID(id) {
		return "", badRequest(name + " must be a valid UUID")
	}
	return strings.ToLower(id), nil
}

// pagination lê ?limit= e ?offset= da URL, com valores padrão e limites.
func pagination(r *http.Request) (limit, offset int, err error) {
	limit, offset = defaultLimit, 0
	q := r.URL.Query()

	if raw := q.Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > maxLimit {
			return 0, 0, badRequest("limit must be an integer between 1 and 100")
		}
	}
	if raw := q.Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return 0, 0, badRequest("offset must be a non-negative integer")
		}
	}
	return limit, offset, nil
}
