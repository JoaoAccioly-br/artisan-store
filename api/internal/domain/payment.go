package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PaymentRecordStatus representa o ciclo de vida de um registro na tabela payments.
type PaymentRecordStatus string

// Estados possíveis de um pagamento registrado.
const (
	PaymentRecordStatusPending  PaymentRecordStatus = "pendente"
	PaymentRecordStatusPaid     PaymentRecordStatus = "pago"
	PaymentRecordStatusExpired  PaymentRecordStatus = "expirado"
	PaymentRecordStatusRefunded PaymentRecordStatus = "estornado"
)

// AllPaymentRecordStatuses lista todos os estados suportados de pagamento.
var AllPaymentRecordStatuses = []PaymentRecordStatus{
	PaymentRecordStatusPending,
	PaymentRecordStatusPaid,
	PaymentRecordStatusExpired,
	PaymentRecordStatusRefunded,
}

// IsValid informa se o status de registro de pagamento é suportado.
func (s PaymentRecordStatus) IsValid() bool {
	switch s {
	case PaymentRecordStatusPending,
		PaymentRecordStatusPaid,
		PaymentRecordStatusExpired,
		PaymentRecordStatusRefunded:
		return true
	default:
		return false
	}
}

// ParsePaymentRecordStatus converte e valida uma string para PaymentRecordStatus.
func ParsePaymentRecordStatus(raw string) (PaymentRecordStatus, error) {
	s := PaymentRecordStatus(strings.ToLower(strings.TrimSpace(raw)))
	if !s.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Status de pagamento inválido: %q", raw), map[string]any{
			"status": "deve ser pendente, pago, expirado ou estornado",
		})
	}
	return s, nil
}

// Provedores suportados na tabela payments.
const (
	PaymentProviderNameFake   = "fake"
	PaymentProviderNamePix    = "pix"
	PaymentProviderNameManual = "manual"
)

// Payment representa um pagamento vinculado a um pedido.
type Payment struct {
	ID            uuid.UUID
	OrderID       uuid.UUID
	Provider      string
	Method        PaymentMethod
	Status        PaymentRecordStatus
	AmountCents   int64
	TxID          string
	ExternalRef   string
	QRCodePayload string
	ExpiresAt     *time.Time
	PaidAt        *time.Time
	RefundedAt    *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PaymentSummary resume os dados de pagamento exibidos junto ao pedido.
type PaymentSummary struct {
	ID            uuid.UUID
	Provider      string
	Method        PaymentMethod
	Status        PaymentRecordStatus
	AmountCents   int64
	TxID          string
	QRCodePayload string
	ExpiresAt     *time.Time
	PaidAt        *time.Time
}

// Summary retorna o resumo compacto do pagamento para composição em respostas de pedido.
func (p Payment) Summary() *PaymentSummary {
	return &PaymentSummary{
		ID:            p.ID,
		Provider:      p.Provider,
		Method:        p.Method,
		Status:        p.Status,
		AmountCents:   p.AmountCents,
		TxID:          p.TxID,
		QRCodePayload: p.QRCodePayload,
		ExpiresAt:     p.ExpiresAt,
		PaidAt:        p.PaidAt,
	}
}
