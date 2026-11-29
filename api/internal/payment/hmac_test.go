package payment_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

func TestWebhookHMACVerification(t *testing.T) {
	const secret = "super-secret-webhook-key"
	rawBody := []byte(`{"txid":"ART123","status":"paid","amount_cents":5000}`)
	validSig := payment.SignWebhookBody(secret, rawBody)

	t.Run("accepts sha256=<hex> and raw <hex> signatures", func(t *testing.T) {
		require.True(t, strings.HasPrefix(validSig, "sha256="))

		hPrefixed := http.Header{}
		hPrefixed.Set(payment.WebhookSignatureHeader, validSig)
		require.NoError(t, payment.VerifyWebhookSignature(secret, hPrefixed, rawBody))

		hUpperPrefix := http.Header{}
		hUpperPrefix.Set(payment.WebhookSignatureHeader, "SHA256="+strings.ToUpper(strings.TrimPrefix(validSig, "sha256=")))
		require.NoError(t, payment.VerifyWebhookSignature(secret, hUpperPrefix, rawBody))

		hRawHex := http.Header{}
		hRawHex.Set(payment.WebhookSignatureHeader, strings.TrimPrefix(validSig, "sha256="))
		require.NoError(t, payment.VerifyWebhookSignature(secret, hRawHex, rawBody))
	})

	t.Run("rejects tampered body, wrong secret, missing header, and malformed signature", func(t *testing.T) {
		hValid := http.Header{}
		hValid.Set(payment.WebhookSignatureHeader, validSig)

		cases := []struct {
			name    string
			secret  string
			headers http.Header
			body    []byte
		}{
			{
				name:    "tampered body",
				secret:  secret,
				headers: hValid,
				body:    []byte(`{"txid":"ART123","status":"paid","amount_cents":5001}`),
			},
			{
				name:    "whitespace change in raw body",
				secret:  secret,
				headers: hValid,
				body:    []byte(`{"txid":"ART123","status":"paid", "amount_cents":5000}`),
			},
			{
				name:    "wrong secret",
				secret:  "other-secret",
				headers: hValid,
				body:    rawBody,
			},
			{
				name:    "empty secret",
				secret:  "   ",
				headers: hValid,
				body:    rawBody,
			},
			{
				name:    "missing header",
				secret:  secret,
				headers: http.Header{},
				body:    rawBody,
			},
			{
				name:   "non-hex signature",
				secret: secret,
				headers: func() http.Header {
					h := http.Header{}
					h.Set(payment.WebhookSignatureHeader, "sha256=not-valid-hex")
					return h
				}(),
				body: rawBody,
			},
			{
				name:   "short hex signature",
				secret: secret,
				headers: func() http.Header {
					h := http.Header{}
					h.Set(payment.WebhookSignatureHeader, "sha256=deadbeef")
					return h
				}(),
				body: rawBody,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := payment.VerifyWebhookSignature(tc.secret, tc.headers, tc.body)
				require.Error(t, err)
				domErr, ok := domain.AsDomainError(err)
				require.True(t, ok)
				assert.Equal(t, domain.CodeUnauthorized, domErr.Code)
				assert.Equal(t, "INVALID_WEBHOOK_SIGNATURE", domErr.Details["reason"])
			})
		}
	})
}
