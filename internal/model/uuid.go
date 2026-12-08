package model

import "regexp"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsValidUUID informa se s tem o formato de um UUID.
// Validar antes de consultar o banco evita erros 500 por IDs malformados.
func IsValidUUID(s string) bool {
	return uuidPattern.MatchString(s)
}
