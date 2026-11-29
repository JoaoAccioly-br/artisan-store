package middleware

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
)

const (
	rawBodyContextKey      contextKey = "raw_request_body"
	rawHeaderContextKey    contextKey = "raw_request_headers"
	pixWebhookPath                    = "/api/v1/public/payments/pix/webhook"
	defaultRawBodyMaxBytes int64      = 1 << 20
)

// IsPixWebhookRoute identifica a rota de webhook Pix onde a assinatura HMAC depende dos bytes brutos.
func IsPixWebhookRoute(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == pixWebhookPath
}

// GetRawBody retorna os bytes brutos capturados pelo middleware CaptureRawBodyForPaths.
func GetRawBody(ctx context.Context) ([]byte, bool) {
	raw, ok := ctx.Value(rawBodyContextKey).([]byte)
	return raw, ok
}

// GetRawHeaders retorna os cabeçalhos HTTP originais capturados junto ao corpo bruto.
func GetRawHeaders(ctx context.Context) (http.Header, bool) {
	h, ok := ctx.Value(rawHeaderContextKey).(http.Header)
	return h, ok
}

// CaptureRawBodyForPaths lê e armazena no contexto o corpo bruto das rotas selecionadas,
// restaurando r.Body para que os handlers/binders subsequentes continuem decodificando JSON normalmente.
func CaptureRawBodyForPaths(maxBytes int64, log *slog.Logger, match func(*http.Request) bool) func(http.Handler) http.Handler {
	if maxBytes <= 0 {
		maxBytes = defaultRawBodyMaxBytes
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if match == nil || !match(r) || r.Body == nil {
				next.ServeHTTP(w, r)
				return
			}

			raw, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
			if err != nil {
				var maxBytesErr *http.MaxBytesError
				if errors.As(err, &maxBytesErr) {
					response.Error(w, log, domain.NewPayloadTooLargeError("Corpo da requisição excede o limite máximo permitido"))
					return
				}
				response.Error(w, log, domain.NewValidationError("Erro ao ler corpo da requisição", nil))
				return
			}
			if int64(len(raw)) > maxBytes {
				response.Error(w, log, domain.NewPayloadTooLargeError("Corpo da requisição excede o limite máximo permitido"))
				return
			}

			r.Body = io.NopCloser(bytes.NewReader(raw))
			ctx := context.WithValue(r.Context(), rawBodyContextKey, raw)
			ctx = context.WithValue(ctx, rawHeaderContextKey, r.Header.Clone())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
