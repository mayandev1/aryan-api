package handler

import (
	"net/http"

	"github.com/mayandev1/aryan-api/internal/middleware"
	"github.com/mayandev1/aryan-api/internal/model"
	"github.com/mayandev1/aryan-api/internal/service"
)

// AuthHandler expõe cadastro de usuários e login.
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register cadastra um usuário.
//
//	@Summary		Register a user
//	@Description	The first user is created without a token and is always ADMIN (role can be omitted).
//	@Description	After that, only an ADMIN can register users and must choose their role:
//	@Description	ADMIN, SALES, LOGISTICS or FINANCE.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		model.RegisterInput	true	"User data (password: 8 to 72 bytes)"
//	@Success		201		{object}	model.User
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse	"Token required (users already exist) or invalid"
//	@Failure		403		{object}	ErrorResponse	"Only ADMIN can register users"
//	@Failure		409		{object}	ErrorResponse	"Email already registered"
//	@Failure		422		{object}	ErrorResponse
//	@Failure		429		{object}	ErrorResponse	"Too many requests"
//	@Router			/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in model.RegisterInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	var caller *model.Principal
	if p, ok := middleware.PrincipalFromContext(r.Context()); ok {
		caller = &p
	}
	user, err := h.svc.Register(r.Context(), in, caller)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

// Login autentica o usuário e devolve um token JWT.
//
//	@Summary	Log in
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		model.LoginInput	true	"Credentials"
//	@Success	200		{object}	model.TokenResponse
//	@Failure	400		{object}	ErrorResponse
//	@Failure	401		{object}	ErrorResponse	"Invalid email or password"
//	@Failure	429		{object}	ErrorResponse	"Too many requests"
//	@Router		/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in model.LoginInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	token, err := h.svc.Login(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, token)
}

// Me devolve os dados do usuário logado, inclusive o setor.
//
//	@Summary	Current user
//	@Tags		auth
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	model.User
//	@Failure	401	{object}	ErrorResponse
//	@Router		/auth/me [get]
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	p, _ := middleware.PrincipalFromContext(r.Context())
	user, err := h.svc.CurrentUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
