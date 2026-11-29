package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

const defaultGatewayTimeout = 10 * time.Second

// PixHTTPConfig configura o adaptador HTTP genérico para gateways Pix externos.
type PixHTTPConfig struct {
	BaseURL       string
	APIKey        string
	WebhookSecret string
	PixKey        string
	MerchantName  string
	MerchantCity  string
	Timeout       time.Duration
	HTTPClient    *http.Client
}

// PixHTTPProvider implementa Provider comunicando-se via HTTP JSON com um gateway Pix genérico.
type PixHTTPProvider struct {
	baseURL       string
	apiKey        string
	webhookSecret string
	pixKey        string
	merchantName  string
	merchantCity  string
	client        *http.Client
}

// NewPixHTTPProvider constrói o adaptador HTTP Pix validando configurações obrigatórias.
func NewPixHTTPProvider(cfg PixHTTPConfig) (*PixHTTPProvider, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, errors.New("pix http provider requires base URL")
	}
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, errors.New("pix http provider requires API key")
	}
	secret := strings.TrimSpace(cfg.WebhookSecret)
	if secret == "" {
		return nil, errors.New("pix http provider requires webhook secret")
	}
	pixKey := strings.TrimSpace(cfg.PixKey)
	if pixKey == "" {
		return nil, errors.New("pix http provider requires pix key")
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultGatewayTimeout
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	merchantName := strings.TrimSpace(cfg.MerchantName)
	if merchantName == "" {
		merchantName = defaultMerchantName
	}
	merchantCity := strings.TrimSpace(cfg.MerchantCity)
	if merchantCity == "" {
		merchantCity = defaultMerchantCity
	}

	return &PixHTTPProvider{
		baseURL:       baseURL,
		apiKey:        apiKey,
		webhookSecret: secret,
		pixKey:        pixKey,
		merchantName:  merchantName,
		merchantCity:  merchantCity,
		client:        client,
	}, nil
}

// Name retorna o identificador do provedor ("pix").
func (p *PixHTTPProvider) Name() string {
	return domain.PaymentProviderNamePix
}

type gatewayCreateChargeRequest struct {
	TxID        string    `json:"txid"`
	OrderID     string    `json:"order_id"`
	OrderNumber int64     `json:"order_number"`
	AmountCents int64     `json:"amount_cents"`
	ExpiresAt   time.Time `json:"expires_at"`
	Description string    `json:"description,omitempty"`
	PixKey      string    `json:"pix_key"`
}

type gatewayCreateChargeResponse struct {
	TxID          string     `json:"txid"`
	ExternalRef   string     `json:"external_ref"`
	QRCodePayload string     `json:"qr_code_payload"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

// CreatePixCharge solicita ao gateway HTTP a emissão de uma cobrança Pix.
func (p *PixHTTPProvider) CreatePixCharge(ctx context.Context, req CreatePixChargeRequest) (*PixCharge, error) {
	if req.AmountCents <= 0 {
		return nil, domain.NewValidationError("Valor da cobrança Pix deve ser positivo", map[string]any{
			"amount_cents": "deve ser maior que zero",
		})
	}

	txid := strings.TrimSpace(req.TxID)
	if txid == "" {
		txid = GenerateTxID(req.OrderID)
	}

	bodyBytes, err := json.Marshal(gatewayCreateChargeRequest{
		TxID:        txid,
		OrderID:     req.OrderID.String(),
		OrderNumber: req.OrderNumber,
		AmountCents: req.AmountCents,
		ExpiresAt:   req.ExpiresAt.UTC(),
		Description: strings.TrimSpace(req.Description),
		PixKey:      p.pixKey,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao serializar requisição de cobrança Pix", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/charges", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, domain.NewInternalError("Erro ao criar requisição HTTP para gateway Pix", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, domain.NewServiceUnavailableError("Gateway Pix indisponível ao criar cobrança", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			slog.Default().Debug("failed to close pix gateway response body", slog.String("error", closeErr.Error()))
		}
	}()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, domain.NewServiceUnavailableError("Erro ao ler resposta do gateway Pix", err)
	}

	if resp.StatusCode >= 500 {
		return nil, domain.NewServiceUnavailableError(
			fmt.Sprintf("Gateway Pix retornou erro HTTP %d", resp.StatusCode),
			errors.New(strings.TrimSpace(string(respBytes))),
		)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, domain.NewInternalError(
			fmt.Sprintf("Gateway Pix rejeitou cobrança com status %d", resp.StatusCode),
			errors.New(strings.TrimSpace(string(respBytes))),
		)
	}

	var gwResp gatewayCreateChargeResponse
	if err := json.Unmarshal(respBytes, &gwResp); err != nil {
		return nil, domain.NewInternalError("Resposta inválida do gateway Pix", err)
	}

	resolvedTxID := strings.TrimSpace(gwResp.TxID)
	if resolvedTxID == "" {
		resolvedTxID = txid
	}

	qrPayload := strings.TrimSpace(gwResp.QRCodePayload)
	if qrPayload == "" {
		generated, brErr := BuildPixBRCode(BRCodeParams{
			PixKey:       p.pixKey,
			MerchantName: p.merchantName,
			MerchantCity: p.merchantCity,
			TxID:         resolvedTxID,
			AmountCents:  req.AmountCents,
			Description:  req.Description,
		})
		if brErr != nil {
			return nil, brErr
		}
		qrPayload = generated
	}

	expiresAt := req.ExpiresAt.UTC()
	if gwResp.ExpiresAt != nil {
		expiresAt = gwResp.ExpiresAt.UTC()
	}

	return &PixCharge{
		TxID:          resolvedTxID,
		ExternalRef:   strings.TrimSpace(gwResp.ExternalRef),
		QRCodePayload: qrPayload,
		ExpiresAt:     expiresAt,
	}, nil
}

// VerifyWebhook valida a assinatura HMAC-SHA256 sobre o corpo bruto da notificação.
func (p *PixHTTPProvider) VerifyWebhook(headers http.Header, rawBody []byte) error {
	return VerifyWebhookSignature(p.webhookSecret, headers, rawBody)
}

// ParseWebhook decodifica e valida o payload do webhook Pix.
func (p *PixHTTPProvider) ParseWebhook(rawBody []byte) (*WebhookEvent, error) {
	return parseWebhookPayload(rawBody)
}

type gatewayRefundRequest struct {
	ExternalRef string `json:"external_ref,omitempty"`
	AmountCents int64  `json:"amount_cents"`
	Reason      string `json:"reason,omitempty"`
}

// RefundPixCharge solicita ao gateway HTTP o estorno de uma cobrança Pix.
func (p *PixHTTPProvider) RefundPixCharge(ctx context.Context, req RefundRequest) error {
	txid := strings.TrimSpace(req.TxID)
	if txid == "" {
		return domain.NewValidationError("txid é obrigatório para estorno Pix", nil)
	}

	bodyBytes, err := json.Marshal(gatewayRefundRequest{
		ExternalRef: strings.TrimSpace(req.ExternalRef),
		AmountCents: req.AmountCents,
		Reason:      strings.TrimSpace(req.Reason),
	})
	if err != nil {
		return domain.NewInternalError("Erro ao serializar requisição de estorno Pix", err)
	}

	endpoint := fmt.Sprintf("%s/charges/%s/refund", p.baseURL, txid)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return domain.NewInternalError("Erro ao criar requisição HTTP de estorno Pix", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return domain.NewServiceUnavailableError("Gateway Pix indisponível ao solicitar estorno", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			slog.Default().Debug("failed to close pix gateway response body", slog.String("error", closeErr.Error()))
		}
	}()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return domain.NewServiceUnavailableError("Erro ao ler resposta de estorno do gateway Pix", err)
	}

	if resp.StatusCode >= 500 {
		return domain.NewServiceUnavailableError(
			fmt.Sprintf("Gateway Pix retornou erro HTTP %d no estorno", resp.StatusCode),
			errors.New(strings.TrimSpace(string(respBytes))),
		)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.NewInternalError(
			fmt.Sprintf("Gateway Pix rejeitou estorno com status %d", resp.StatusCode),
			errors.New(strings.TrimSpace(string(respBytes))),
		)
	}

	return nil
}
