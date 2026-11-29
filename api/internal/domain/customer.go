package domain

import (
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// AnonymizedCustomerName identifica registros de cliente anonimizados conforme a LGPD.
const AnonymizedCustomerName = "Cliente Anonimizado"

// Customer representa um cliente cadastrado ou vinculado automaticamente no checkout.
type Customer struct {
	ID           uuid.UUID
	Name         string
	Phone        string
	Email        string
	Notes        string
	AnonymizedAt *time.Time
	Addresses    []CustomerAddress
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// IsAnonymized informa se o cliente já teve seus dados pessoais anonimizados.
func (c Customer) IsAnonymized() bool {
	return c.AnonymizedAt != nil
}

// CustomerAddress representa um endereço salvo para um cliente.
type CustomerAddress struct {
	ID           uuid.UUID
	CustomerID   uuid.UUID
	Street       string
	Number       string
	Complement   string
	Neighborhood string
	City         string
	State        string
	ZipCode      string
	Reference    string
	IsDefault    bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NormalizePhoneDigits remove caracteres não numéricos de um telefone para comparação/índice único.
func NormalizePhoneDigits(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeCEP extrai e valida os 8 dígitos de um CEP brasileiro.
func NormalizeCEP(raw string) (string, error) {
	digits := NormalizePhoneDigits(raw)
	if len(digits) != 8 {
		return "", NewValidationError("CEP deve conter exatamente 8 dígitos", map[string]any{
			"zip_code": "informe um CEP válido com 8 dígitos",
		})
	}
	return digits, nil
}
