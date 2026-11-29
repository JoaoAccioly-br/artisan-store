package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// PublicCreateOrder cria um pedido público com idempotência e reserva transacional de estoque.
func (s *Server) PublicCreateOrder(ctx context.Context, request oapi.PublicCreateOrderRequestObject) (oapi.PublicCreateOrderResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	orderType, err := domain.ParseOrderType(string(request.Body.Type))
	if err != nil {
		return nil, err
	}
	paymentMethod, err := domain.ParsePaymentMethod(string(request.Body.PaymentMethod))
	if err != nil {
		return nil, err
	}

	order, replayed, err := s.orders.CreatePublicOrder(ctx, request.Params.IdempotencyKey, service.CreatePublicOrderInput{
		Type:            orderType,
		CustomerName:    request.Body.CustomerName,
		CustomerPhone:   request.Body.CustomerPhone,
		CustomerEmail:   derefString(request.Body.CustomerEmail),
		DeliveryAddress: toDomainDeliveryAddress(request.Body.DeliveryAddress),
		PaymentMethod:   paymentMethod,
		ChangeForCents:  request.Body.ChangeForCents,
		Notes:           derefString(request.Body.Notes),
		ScheduledFor:    request.Body.ScheduledFor,
		Items:           toServiceOrderItemInputs(request.Body.Items),
	})
	if err != nil {
		return nil, err
	}

	resp := toOAPIPublicOrder(*order)
	if replayed {
		return oapi.PublicCreateOrder200JSONResponse(resp), nil
	}
	return oapi.PublicCreateOrder201JSONResponse(resp), nil
}

// PublicGetOrder consulta o acompanhamento público de um pedido validando o public_token.
func (s *Server) PublicGetOrder(ctx context.Context, request oapi.PublicGetOrderRequestObject) (oapi.PublicGetOrderResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}

	order, err := s.orders.GetPublicOrder(ctx, uuid.UUID(request.Id), request.Params.Token)
	if err != nil {
		return nil, err
	}

	return oapi.PublicGetOrder200JSONResponse(toOAPIPublicOrder(*order)), nil
}

func toDomainDeliveryAddress(addr *oapi.OrderDeliveryAddress) *domain.DeliveryAddress {
	if addr == nil {
		return nil
	}
	return &domain.DeliveryAddress{
		Street:       addr.Street,
		Number:       addr.Number,
		Complement:   derefString(addr.Complement),
		Neighborhood: addr.Neighborhood,
		City:         addr.City,
		State:        addr.State,
		ZipCode:      addr.ZipCode,
		Reference:    derefString(addr.Reference),
	}
}

func toOAPIDeliveryAddress(addr *domain.DeliveryAddress) *oapi.OrderDeliveryAddress {
	if addr == nil {
		return nil
	}
	var complement *string
	if addr.Complement != "" {
		c := addr.Complement
		complement = &c
	}
	var reference *string
	if addr.Reference != "" {
		r := addr.Reference
		reference = &r
	}
	return &oapi.OrderDeliveryAddress{
		Street:       addr.Street,
		Number:       addr.Number,
		Complement:   complement,
		Neighborhood: addr.Neighborhood,
		City:         addr.City,
		State:        addr.State,
		ZipCode:      addr.ZipCode,
		Reference:    reference,
	}
}

func toServiceOrderItemInputs(items []oapi.CreateOrderItemRequest) []service.OrderItemInput {
	out := make([]service.OrderItemInput, 0, len(items))
	for _, it := range items {
		out = append(out, service.OrderItemInput{
			ProductVariantID: uuid.UUID(it.ProductVariantId),
			Quantity:         it.Quantity,
			Notes:            derefString(it.Notes),
		})
	}
	return out
}

func toOAPIPublicOrder(o domain.Order) oapi.PublicOrderResponse {
	items := make([]oapi.PublicOrderItemResponse, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, oapi.PublicOrderItemResponse{
			Id:               it.ID,
			ProductId:        it.ProductID,
			ProductVariantId: it.ProductVariantID,
			ProductName:      it.ProductNameSnapshot,
			VariantName:      it.VariantNameSnapshot,
			ServiceType:      oapi.ServiceType(it.ServiceTypeSnapshot),
			PriceCents:       it.PriceSnapshotCents,
			Quantity:         it.Quantity,
			LineTotalCents:   it.LineTotalCents(),
			Notes:            it.Notes,
		})
	}

	return oapi.PublicOrderResponse{
		Id:                   o.ID,
		OrderNumber:          o.OrderNumber,
		PublicToken:          o.PublicToken,
		Origin:               oapi.OrderOrigin(o.Origin),
		Type:                 oapi.OrderType(o.Type),
		Status:               oapi.OrderStatus(o.Status),
		CustomerName:         o.CustomerName,
		DeliveryAddress:      toOAPIDeliveryAddress(o.DeliveryAddress),
		SubtotalCents:        o.SubtotalCents,
		DeliveryFeeCents:     o.DeliveryFeeCents,
		DiscountCents:        o.DiscountCents,
		TotalCents:           o.TotalCents,
		ChangeForCents:       o.ChangeForCents,
		PaymentMethod:        oapi.PaymentMethod(o.PaymentMethod),
		PaymentStatus:        oapi.PaymentStatus(o.PaymentStatus),
		Notes:                o.Notes,
		CancellationReason:   o.CancellationReason,
		ScheduledFor:         o.ScheduledFor,
		ReservationExpiresAt: o.ReservationExpiresAt,
		ConfirmedAt:          o.ConfirmedAt,
		CancelledAt:          o.CancelledAt,
		Items:                items,
		CreatedAt:            o.CreatedAt,
		UpdatedAt:            o.UpdatedAt,
	}
}
