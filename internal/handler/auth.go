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
//	@Description	The first user can be created without a token. After that, only logged-in users can register new users.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		model.RegisterInput	true	"User data (password: 8 to 72 bytes)"
//	@Success		201		{object}	model.User
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse	"Token required (users already exist) or invalid"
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

	_, authenticated := middleware.UserIDFromContext(r.Context())
	user, err := h.svc.Register(r.Context(), in, authenticated)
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
