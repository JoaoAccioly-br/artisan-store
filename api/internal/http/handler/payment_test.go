package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

type stubPaymentUseCase struct {
	listOrderPaymentsFn func(ctx context.Context, orderID uuid.UUID) ([]domain.Payment, error)
	handlePixWebhookFn  func(ctx context.Context, headers http.Header, rawBody []byte) (string, error)
}

func (s *stubPaymentUseCase) ListOrderPayments(ctx context.Context, orderID uuid.UUID) ([]domain.Payment, error) {
	if s.listOrderPaymentsFn != nil {
		return s.listOrderPaymentsFn(ctx, orderID)
	}
	return nil, nil
}

func (s *stubPaymentUseCase) HandlePixWebhook(ctx context.Context, headers http.Header, rawBody []byte) (string, error) {
	if s.handlePixWebhookFn != nil {
		return s.handlePixWebhookFn(ctx, headers, rawBody)
	}
	return "", nil
}

func TestPaymentHandlers(t *testing.T) {
	orderID := uuid.New()
	payID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	t.Run("nil dependency returns internal error", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{})
		_, err := srv.PublicPixWebhook(context.Background(), oapi.PublicPixWebhookRequestObject{})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)

		_, err = srv.AdminListOrderPayments(context.Background(), oapi.AdminListOrderPaymentsRequestObject{Id: orderID})
		require.Error(t, err)
	})

	t.Run("PublicPixWebhook forwards signature header and maps errors", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{
			Payments: &stubPaymentUseCase{
				handlePixWebhookFn: func(_ context.Context, headers http.Header, rawBody []byte) (string, error) {
					sig := headers.Get(payment.WebhookSignatureHeader)
					if sig != "sha256=valid" {
						return "", domain.NewInvalidWebhookSignatureError("Assinatura inválida")
					}
					assert.NotEmpty(t, rawBody)
					return "confirmed", nil
				},
			},
		})

		txid := "ART123"
		paidStatus := "paid"
		amt := int64(1000)

		_, err := srv.PublicPixWebhook(context.Background(), oapi.PublicPixWebhookRequestObject{
			Params: oapi.PublicPixWebhookParams{XWebhookSignature: "sha256=bad"},
			Body:   &oapi.PublicPixWebhookJSONRequestBody{Txid: &txid, Status: &paidStatus, AmountCents: &amt},
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeUnauthorized, domErr.Code)
		assert.Equal(t, "INVALID_WEBHOOK_SIGNATURE", domErr.Details["reason"])

		resp, err := srv.PublicPixWebhook(context.Background(), oapi.PublicPixWebhookRequestObject{
			Params: oapi.PublicPixWebhookParams{XWebhookSignature: "sha256=valid"},
			Body:   &oapi.PublicPixWebhookJSONRequestBody{Txid: &txid, Status: &paidStatus, AmountCents: &amt},
		})
		require.NoError(t, err)
		okResp := resp.(oapi.PublicPixWebhook200JSONResponse)
		assert.True(t, okResp.Received)
		assert.Equal(t, "confirmed", okResp.Status)
	})

	t.Run("AdminListOrderPayments maps domain payments", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{
			Payments: &stubPaymentUseCase{
				listOrderPaymentsFn: func(_ context.Context, id uuid.UUID) ([]domain.Payment, error) {
					assert.Equal(t, orderID, id)
					return []domain.Payment{{
						ID: payID, OrderID: orderID, Provider: "fake", Method: domain.PaymentMethodPixOnline,
						Status: domain.PaymentRecordStatusPaid, AmountCents: 2500, TxID: "ART999",
						QRCodePayload: "000201", PaidAt: &now, CreatedAt: now, UpdatedAt: now,
					}}, nil
				},
			},
		})

		resp, err := srv.AdminListOrderPayments(context.Background(), oapi.AdminListOrderPaymentsRequestObject{Id: orderID})
		require.NoError(t, err)
		listResp := resp.(oapi.AdminListOrderPayments200JSONResponse)
		require.Len(t, listResp.Data, 1)
		assert.Equal(t, oapi.PaymentRecordStatusPago, listResp.Data[0].Status)
		require.NotNil(t, listResp.Data[0].Txid)
		assert.Equal(t, "ART999", *listResp.Data[0].Txid)
	})
}
