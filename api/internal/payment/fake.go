package payment

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

const defaultFakePixKey = "pix@doceria.local"

// FakeProviderConfig configura o provedor Pix local/determinístico para desenvolvimento e testes.
type FakeProviderConfig struct {
	WebhookSecret string
	PixKey        string
	MerchantName  string
	MerchantCity  string
}

// FakeProvider implementa Provider gerando BR Codes reais em memória e validando webhooks via HMAC-SHA256.
type FakeProvider struct {
	webhookSecret string
	pixKey        string
	merchantName  string
	merchantCity  string
}

// NewFakeProvider cria um FakeProvider com defaults seguros para desenvolvimento e testes.
func NewFakeProvider(cfg FakeProviderConfig) *FakeProvider {
	pixKey := strings.TrimSpace(cfg.PixKey)
	if pixKey == "" {
		pixKey = defaultFakePixKey
	}
	merchantName := strings.TrimSpace(cfg.MerchantName)
	if merchantName == "" {
		merchantName = defaultMerchantName
	}
	merchantCity := strings.TrimSpace(cfg.MerchantCity)
	if merchantCity == "" {
		merchantCity = defaultMerchantCity
	}

	return &FakeProvider{
		webhookSecret: strings.TrimSpace(cfg.WebhookSecret),
		pixKey:        pixKey,
		merchantName:  merchantName,
		merchantCity:  merchantCity,
	}
}

// Name retorna o identificador do provedor ("fake").
func (p *FakeProvider) Name() string {
	return domain.PaymentProviderNameFake
}

// CreatePixCharge gera um Pix Copia-e-Cola determinístico sem chamadas de rede.
func (p *FakeProvider) CreatePixCharge(_ context.Context, req CreatePixChargeRequest) (*PixCharge, error) {
	if req.AmountCents <= 0 {
		return nil, domain.NewValidationError("Valor da cobrança Pix deve ser positivo", map[string]any{
			"amount_cents": "deve ser maior que zero",
		})
	}

	txid := strings.TrimSpace(req.TxID)
	if txid == "" {
		txid = GenerateTxID(req.OrderID)
	}

	desc := strings.TrimSpace(req.Description)
	if desc == "" && req.OrderNumber > 0 {
		desc = fmt.Sprintf("Pedido #%d", req.OrderNumber)
	}

	payload, err := BuildPixBRCode(BRCodeParams{
		PixKey:       p.pixKey,
		MerchantName: p.merchantName,
		MerchantCity: p.merchantCity,
		TxID:         txid,
		AmountCents:  req.AmountCents,
		Description:  desc,
	})
	if err != nil {
		return nil, err
	}

	return &PixCharge{
		TxID:          txid,
		ExternalRef:   "fake_" + txid,
		QRCodePayload: payload,
		ExpiresAt:     req.ExpiresAt.UTC(),
	}, nil
}

// VerifyWebhook valida a assinatura HMAC-SHA256 sobre o corpo bruto do webhook.
func (p *FakeProvider) VerifyWebhook(headers http.Header, rawBody []byte) error {
	return VerifyWebhookSignature(p.webhookSecret, headers, rawBody)
}

// ParseWebhook decodifica e valida o payload do webhook Pix.
func (p *FakeProvider) ParseWebhook(rawBody []byte) (*WebhookEvent, error) {
	return parseWebhookPayload(rawBody)
}

// RefundPixCharge realiza estorno no-op no provedor fake validando o identificador da transação.
func (p *FakeProvider) RefundPixCharge(_ context.Context, req RefundRequest) error {
	if strings.TrimSpace(req.TxID) == "" {
		return domain.NewValidationError("txid é obrigatório para estorno Pix", nil)
	}
	return nil
}
