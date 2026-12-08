package model

import "time"

// Customer é um cliente cadastrado.
type Customer struct {
	ID        string    `json:"id" example:"3f1c2a9e-8b7d-4c6e-9f2a-1b2c3d4e5f60"`
	Name      string    `json:"name" example:"Ana Souza"`
	Email     string    `json:"email" example:"ana@example.com"`
	Phone     *string   `json:"phone" example:"+55 11 91234-5678"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CustomerInput são os dados aceitos para criar ou atualizar um cliente.
type CustomerInput struct {
	Name  string  `json:"name" example:"Ana Souza"`
	Email string  `json:"email" example:"ana@example.com"`
	Phone *string `json:"phone" example:"+55 11 91234-5678"`
}
