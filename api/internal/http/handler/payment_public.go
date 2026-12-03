package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

// PublicPixWebhook processa notificações Pix autenticadas via HMAC-SHA256 sobre os bytes brutos.
func (s *Server) PublicPixWebhook(ctx context.Context, request oapi.PublicPixWebhookRequestObject) (oapi.PublicPixWebhookResponseObject, error) {
	if s.payments == nil {
		return nil, domain.NewInternalError("Serviço de pagamentos não configurado", nil)
	}

	rawBody, ok := middleware.GetRawBody(ctx)
	if !ok {
		if request.Body == nil {
			rawBody = nil
		} else {
			encoded, err := json.Marshal(request.Body)
			if err != nil {
				return nil, domain.NewInvalidJSONError(err)
			}
			rawBody = encoded
		}
	}

	headers, hasHeaders := middleware.GetRawHeaders(ctx)
	if !hasHeaders {
		headers = http.Header{}
		if request.Params.XWebhookSignature != "" {
			headers.Set(payment.WebhookSignatureHeader, request.Params.XWebhookSignature)
		}
	}

	status, err := s.payments.HandlePixWebhook(ctx, headers, rawBody)
	if err != nil {
		if s.metrics != nil {
			s.metrics.IncPixWebhook("error")
		}
		return nil, err
	}

	if s.metrics != nil {
		s.metrics.IncPixWebhook("ok")
	}

	return oapi.PublicPixWebhook200JSONResponse{
		Received: true,
		Status:   status,
	}, nil
}

// AdminListOrderPayments lista os registros de pagamento vinculados a um pedido.
func (s *Server) AdminListOrderPayments(ctx context.Context, request oapi.AdminListOrderPaymentsRequestObject) (oapi.AdminListOrderPaymentsResponseObject, error) {
	if s.payments == nil {
		return nil, domain.NewInternalError("Serviço de pagamentos não configurado", nil)
	}

	payments, err := s.payments.ListOrderPayments(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	data := make([]oapi.PaymentResponse, 0, len(payments))
	for _, p := range payments {
		data = append(data, toOAPIPayment(p))
	}

	return oapi.AdminListOrderPayments200JSONResponse{
		Data: data,
	}, nil
}

func toOAPIPayment(p domain.Payment) oapi.PaymentResponse {
	var txid *string
	if p.TxID != "" {
		v := p.TxID
		txid = &v
	}
	var extRef *string
	if p.ExternalRef != "" {
		v := p.ExternalRef
		extRef = &v
	}

	return oapi.PaymentResponse{
		Id:            p.ID,
		OrderId:       p.OrderID,
		Provider:      p.Provider,
		Method:        oapi.PaymentMethod(p.Method),
		Status:        oapi.PaymentRecordStatus(p.Status),
		AmountCents:   p.AmountCents,
		Txid:          txid,
		ExternalRef:   extRef,
		QrCodePayload: p.QRCodePayload,
		ExpiresAt:     p.ExpiresAt,
		PaidAt:        p.PaidAt,
		RefundedAt:    p.RefundedAt,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}
