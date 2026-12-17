package handler

import (
	"net/http"

	"github.com/mayandev1/aryan-api/internal/model"
	"github.com/mayandev1/aryan-api/internal/service"
)

// UserHandler expõe o gerenciamento de usuários (somente ADMIN).
type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// UserListResponse é a resposta paginada da listagem de usuários.
type UserListResponse struct {
	Data   []model.User `json:"data"`
	Limit  int          `json:"limit" example:"20"`
	Offset int          `json:"offset" example:"0"`
}

// List lista os usuários com paginação.
//
//	@Summary		List users
//	@Description	Roles: ADMIN.
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit	query		int	false	"Page size (1-100)"	default(20)
//	@Param			offset	query		int	false	"Items to skip"		default(0)
//	@Success		200		{object}	UserListResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Router			/users [get]
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := pagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	users, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, UserListResponse{Data: users, Limit: limit, Offset: offset})
}

// UpdateRole muda o setor de um usuário.
//
//	@Summary		Change a user's role
//	@Description	Roles: ADMIN. Takes effect on the user's next request, without a new login.
//	@Description	The system always keeps at least one ADMIN.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Param			body	body		model.UpdateRoleInput	true	"New role"
//	@Success		200		{object}	model.User
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse	"Would leave the system without an ADMIN"
//	@Failure		422		{object}	ErrorResponse	"Unknown role"
//	@Router			/users/{id}/role [patch]
func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	var in model.UpdateRoleInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	user, err := h.svc.UpdateRole(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
