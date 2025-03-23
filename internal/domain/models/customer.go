package models

import "time"

// Customer representa os dados do cliente.
type Customer struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Active            bool      `json:"active"`
	Type              string    `json:"type"`
	Name              string    `json:"name"`
	RazaoSocial       *string   `json:"razao_social"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	GenericName       string    `json:"generic_name"`
	Email             string    `json:"email"`
	CNPJ              *string   `json:"cnpj"`
	StateRegistration *string   `json:"state_registration"`
	CPF               string    `json:"cpf"`
	Birthday          time.Time `json:"birthday"`
	// Phone             Phone     `gorm:"embedded" json:"phone"`
	Newsletter bool      `json:"newsletter"`
	Whatsapp   bool      `json:"whatsapp"`
	IP         string    `json:"ip"`
	Anonymized bool      `json:"anonymized"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
