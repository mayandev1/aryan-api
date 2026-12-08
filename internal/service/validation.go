// Package service contém as regras de negócio. Ele valida e normaliza os
// dados antes de chamar o repositório.
package service

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mayandev1/aryan-api/internal/model"
)

const (
	maxNameLength  = 100
	maxEmailLength = 255
)

var phonePattern = regexp.MustCompile(`^\+?[0-9 ()-]{8,20}$`)

// validator acumula erros por campo para responder todos de uma vez.
type validator struct {
	fields map[string]string
}

func (v *validator) add(field, msg string) {
	if v.fields == nil {
		v.fields = map[string]string{}
	}
	if _, exists := v.fields[field]; !exists {
		v.fields[field] = msg
	}
}

func (v *validator) err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &model.ValidationError{Fields: v.fields}
}

// normalizeName remove espaços das pontas e valida o tamanho.
func normalizeName(v *validator, field, name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		v.add(field, "is required")
	case utf8.RuneCountInString(name) > maxNameLength:
		v.add(field, fmt.Sprintf("must have at most %d characters", maxNameLength))
	}
	return name
}

// normalizeEmail guarda o e-mail em minúsculas e sem espaços, garantindo
// que "Ana@X.com" e "ana@x.com" sejam tratados como o mesmo endereço.
func normalizeEmail(v *validator, field, email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		v.add(field, "is required")
		return email
	}
	if len(email) > maxEmailLength {
		v.add(field, fmt.Sprintf("must have at most %d characters", maxEmailLength))
		return email
	}

	// ParseAddress também aceita formatos como "Ana <ana@x.com>"; exigimos
	// que o resultado seja exatamente o endereço informado.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		v.add(field, "must be a valid email address")
	}
	return email
}

func validateCustomerInput(in model.CustomerInput) (model.CustomerInput, error) {
	var v validator

	in.Name = normalizeName(&v, "name", in.Name)
	in.Email = normalizeEmail(&v, "email", in.Email)

	if in.Phone != nil {
		phone := strings.TrimSpace(*in.Phone)
		switch {
		case phone == "":
			in.Phone = nil // telefone em branco é tratado como "não informado"
		case !phonePattern.MatchString(phone):
			v.add("phone", "must have 8 to 20 characters: digits, spaces, parentheses, hyphens and an optional leading +")
		default:
			in.Phone = &phone
		}
	}

	return in, v.err()
}
