package model

import "time"

// User é um usuário que pode se autenticar na API.
// PasswordHash nunca é serializado em JSON (json:"-").
type User struct {
	ID           string    `json:"id" example:"5a6b7c8d-9e0f-4a1b-8c2d-3e4f5a6b7c8d"`
	Name         string    `json:"name" example:"Maria Admin"`
	Email        string    `json:"email" example:"maria@example.com"`
	Role         Role      `json:"role" example:"ADMIN" enums:"ADMIN,SALES,LOGISTICS,FINANCE"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RegisterInput são os dados para cadastrar um usuário.
// Role é opcional no primeiro cadastro (que é sempre ADMIN) e obrigatório
// nos demais.
type RegisterInput struct {
	Name     string `json:"name" example:"Maria Admin"`
	Email    string `json:"email" example:"maria@example.com"`
	Password string `json:"password" example:"uma-senha-forte-123"`
	Role     Role   `json:"role,omitempty" example:"ADMIN" enums:"ADMIN,SALES,LOGISTICS,FINANCE"`
}

// UpdateRoleInput muda o setor de um usuário.
type UpdateRoleInput struct {
	Role Role `json:"role" example:"SALES" enums:"ADMIN,SALES,LOGISTICS,FINANCE"`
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
