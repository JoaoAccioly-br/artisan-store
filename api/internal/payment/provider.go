package payment

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

// CreatePixChargeRequest contém os dados necessários para emitir uma cobrança Pix.
type CreatePixChargeRequest struct {
	OrderID     uuid.UUID
	OrderNumber int64
	TxID        string
	AmountCents int64
	ExpiresAt   time.Time
	Description string
}

// PixCharge representa a cobrança Pix emitida por um provedor de pagamento.
type PixCharge struct {
	TxID          string
	ExternalRef   string
	QRCodePayload string
	ExpiresAt     time.Time
}

// WebhookEvent representa a notificação de pagamento normalizada recebida via webhook Pix.
type WebhookEvent struct {
	TxID        string
	Status      string
	AmountCents int64
	PaidAt      *time.Time
	ExternalRef string
}

// RefundRequest contém os parâmetros para estorno de uma cobrança Pix.
type RefundRequest struct {
	TxID        string
	ExternalRef string
	AmountCents int64
	Reason      string
}

// Provider abstrai a integração com o provedor de cobranças e webhooks Pix.
type Provider interface {
	Name() string
	CreatePixCharge(ctx context.Context, req CreatePixChargeRequest) (*PixCharge, error)
	VerifyWebhook(headers http.Header, rawBody []byte) error
	ParseWebhook(rawBody []byte) (*WebhookEvent, error)
	RefundPixCharge(ctx context.Context, req RefundRequest) error
}

// GenerateTxID gera um identificador alfanumérico compatível com o padrão BACEN (35 chars) a partir do ID do pedido.
func GenerateTxID(orderID uuid.UUID) string {
	return "ART" + strings.ToUpper(hex.EncodeToString(orderID[:]))
}

type rawWebhookPayload struct {
	TxID        string     `json:"txid"`
	Status      string     `json:"status"`
	AmountCents int64      `json:"amount_cents"`
	PaidAt      *time.Time `json:"paid_at"`
	ExternalRef string     `json:"external_ref"`
}

func parseWebhookPayload(rawBody []byte) (*WebhookEvent, error) {
	if len(rawBody) == 0 {
		return nil, domain.NewValidationError("Corpo do webhook Pix vazio", nil)
	}

	var p rawWebhookPayload
	if err := json.Unmarshal(rawBody, &p); err != nil {
		return nil, domain.NewInvalidJSONError(err)
	}

	txid := strings.TrimSpace(p.TxID)
	status := strings.ToLower(strings.TrimSpace(p.Status))

	details := make(map[string]any)
	if txid == "" {
		details["txid"] = "txid é obrigatório"
	}
	if status == "" {
		details["status"] = "status é obrigatório"
	}
	if p.AmountCents <= 0 {
		details["amount_cents"] = "amount_cents deve ser positivo"
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Payload de webhook Pix inválido", details)
	}

	return &WebhookEvent{
		TxID:        txid,
		Status:      normalizeWebhookStatus(status),
		AmountCents: p.AmountCents,
		PaidAt:      p.PaidAt,
		ExternalRef: strings.TrimSpace(p.ExternalRef),
	}, nil
}

func normalizeWebhookStatus(raw string) string {
	switch raw {
	case "paid", "pago", "confirmed", "concluida", "settled":
		return "paid"
	case "expired", "expirado":
		return "expired"
	case "refunded", "estornado", "devolvido":
		return "refunded"
	default:
		return raw
	}
}
