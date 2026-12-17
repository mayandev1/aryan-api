package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/mayandev1/aryan-api/internal/model"
)

// maxBodyBytes limita o tamanho do corpo das requisições (1 MiB).
const maxBodyBytes = 1 << 20

// ErrorResponse é o formato padrão de erro da API.
type ErrorResponse struct {
	Error  string            `json:"error" example:"validation failed"`
	Fields map[string]string `json:"fields,omitempty"`
}

// requestError representa um problema na requisição em si (JSON inválido,
// parâmetro malformado) e vira 400 Bad Request.
type requestError struct {
	msg string
}

func (e *requestError) Error() string { return e.msg }

func badRequest(msg string) error { return &requestError{msg: msg} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encoding response", "err", err)
	}
}

// writeError traduz os erros das camadas internas em respostas HTTP.
// Erros desconhecidos viram 500 sem expor detalhes ao cliente.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		reqErr        *requestError
		valErr        *model.ValidationError
		transitionErr *model.StatusTransitionError
	)

	switch {
	case errors.As(err, &reqErr):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: reqErr.msg})
		return
	case errors.As(err, &valErr):
		writeJSON(w, http.StatusUnprocessableEntity, ErrorResponse{Error: "validation failed", Fields: valErr.Fields})
		return
	case errors.As(err, &transitionErr):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: transitionErr.Error()})
		return
	}

	// Responde com a mensagem do erro de domínio, não com err.Error(),
	// para não vazar o contexto interno ("getting customer: ...").
	for _, known := range domainErrors {
		if errors.Is(err, known.err) {
			if known.status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", `Bearer realm="aryan-api"`)
			}
			writeJSON(w, known.status, ErrorResponse{Error: known.err.Error()})
			return
		}
	}

	slog.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
	writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
}

// domainErrors associa cada erro de domínio ao seu status HTTP.
var domainErrors = []struct {
	err    error
	status int
}{
	{model.ErrNotFound, http.StatusNotFound},
	{model.ErrEmailAlreadyExists, http.StatusConflict},
	{model.ErrCustomerHasOrders, http.StatusConflict},
	// O cliente informado no corpo do pedido não existe: a requisição é
	// válida em formato, mas não pode ser processada.
	{model.ErrCustomerNotFound, http.StatusUnprocessableEntity},
	{model.ErrOrderNotEditable, http.StatusConflict},
	{model.ErrConcurrentUpdate, http.StatusConflict},
	{model.ErrInvalidCredentials, http.StatusUnauthorized},
	{model.ErrAuthRequired, http.StatusUnauthorized},
	{model.ErrForbidden, http.StatusForbidden},
	{model.ErrLastAdmin, http.StatusConflict},
}

// decodeJSON lê um único objeto JSON do corpo, recusando campos desconhecidos.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return badRequest(jsonErrorMessage(err))
	}
	if dec.More() {
		return badRequest("request body must contain a single JSON object")
	}
	return nil
}

// jsonErrorMessage descreve o problema do JSON sem expor detalhes internos
// (como o nome das structs Go, que aparecem nas mensagens originais).
func jsonErrorMessage(err error) string {
	var (
		maxErr    *http.MaxBytesError
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
	)

	switch {
	case errors.As(err, &maxErr):
		return "request body too large"
	case errors.Is(err, io.EOF):
		return "request body is empty"
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return "malformed JSON"
	case errors.As(err, &typeErr):
		if typeErr.Field != "" {
			return fmt.Sprintf("field %q has an invalid type", typeErr.Field)
		}
		return "request body must be a JSON object"
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// Mensagem do DisallowUnknownFields: só o nome do campo enviado.
		return "unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field ")
	default:
		return "invalid JSON body"
	}
}
