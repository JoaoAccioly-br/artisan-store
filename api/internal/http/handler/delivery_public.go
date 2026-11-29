package handler

import (
	"context"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
)

// PublicQuoteDelivery calcula taxa e tempo estimado de entrega por CEP e/ou bairro.
func (s *Server) PublicQuoteDelivery(ctx context.Context, request oapi.PublicQuoteDeliveryRequestObject) (oapi.PublicQuoteDeliveryResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	quote, err := s.deliveries.QuoteDelivery(
		ctx,
		derefString(request.Body.ZipCode),
		derefString(request.Body.Neighborhood),
	)
	if err != nil {
		return nil, err
	}

	return oapi.PublicQuoteDelivery200JSONResponse{
		ZoneId:           quote.ZoneID,
		Neighborhood:     quote.Neighborhood,
		FeeCents:         quote.FeeCents,
		EstimatedMinutes: quote.EstimatedMinutes,
	}, nil
}
