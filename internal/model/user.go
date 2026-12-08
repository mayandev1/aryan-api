package model

import "time"

// User é um usuário que pode se autenticar na API.
// PasswordHash nunca é serializado em JSON (json:"-").
type User struct {
	ID           string    `json:"id" example:"5a6b7c8d-9e0f-4a1b-8c2d-3e4f5a6b7c8d"`
	Name         string    `json:"name" example:"Maria Admin"`
	Email        string    `json:"email" example:"maria@example.com"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RegisterInput são os dados para cadastrar um usuário.
type RegisterInput struct {
	Name     string `json:"name" example:"Maria Admin"`
	Email    string `json:"email" example:"maria@example.com"`
	Password string `json:"password" example:"uma-senha-forte-123"`
}

// LoginInput são as credenciais de login.
type LoginInput struct {
	Email    string `json:"email" example:"maria@example.com"`
	Password string `json:"password" example:"uma-senha-forte-123"`
}

// TokenResponse é o token devolvido após o login.
type TokenResponse struct {
	AccessToken string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType   string `json:"token_type" example:"Bearer"`
	ExpiresIn   int64  `json:"expires_in" example:"86400"` // em segundos
}
