package payment

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

// WebhookSignatureHeader identifica o cabeçalho HTTP contendo a assinatura HMAC-SHA256 do webhook.
const WebhookSignatureHeader = "X-Webhook-Signature"

// SignWebhookBody gera a assinatura HMAC-SHA256 no formato "sha256=<hex>" sobre o corpo bruto.
func SignWebhookBody(secret string, rawBody []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature valida X-Webhook-Signature em tempo constante suportando "sha256=<hex>" e "<hex>".
func VerifyWebhookSignature(secret string, headers http.Header, rawBody []byte) error {
	if strings.TrimSpace(secret) == "" {
		return domain.NewInvalidWebhookSignatureError("Segredo do webhook Pix não configurado")
	}

	rawSig := strings.TrimSpace(headers.Get(WebhookSignatureHeader))
	if rawSig == "" {
		return domain.NewInvalidWebhookSignatureError("Cabeçalho X-Webhook-Signature ausente")
	}

	hexPart := rawSig
	if len(rawSig) >= 7 && strings.EqualFold(rawSig[:7], "sha256=") {
		hexPart = strings.TrimSpace(rawSig[7:])
	}

	providedMAC, err := hex.DecodeString(hexPart)
	if err != nil || len(providedMAC) != sha256.Size {
		return domain.NewInvalidWebhookSignatureError("Formato de assinatura do webhook inválido")
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	expectedMAC := mac.Sum(nil)

	if !hmac.Equal(providedMAC, expectedMAC) {
		return domain.NewInvalidWebhookSignatureError("Assinatura HMAC do webhook inválida")
	}

	return nil
}
