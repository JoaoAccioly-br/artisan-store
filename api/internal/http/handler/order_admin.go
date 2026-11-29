package handler

import (
	"context"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// AdminListOrders lista pedidos paginados com filtros por status, origem, pagamento e período.
func (s *Server) AdminListOrders(ctx context.Context, request oapi.AdminListOrdersRequestObject) (oapi.AdminListOrdersResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}

	filter := service.OrderListFilter{
		From: request.Params.From,
		To:   request.Params.To,
	}
	if request.Params.Status != nil {
		parsed, err := domain.ParseOrderStatus(string(*request.Params.Status))
		if err != nil {
			return nil, err
		}
		filter.Status = &parsed
	}
	if request.Params.Origin != nil {
		parsed, err := domain.ParseOrderOrigin(string(*request.Params.Origin))
		if err != nil {
			return nil, err
		}
		filter.Origin = &parsed
	}
	if request.Params.PaymentMethod != nil {
		parsed, err := domain.ParsePaymentMethod(string(*request.Params.PaymentMethod))
		if err != nil {
			return nil, err
		}
		filter.PaymentMethod = &parsed
	}
	if request.Params.PaymentStatus != nil {
		parsed, err := domain.ParsePaymentStatus(string(*request.Params.PaymentStatus))
		if err != nil {
			return nil, err
		}
		filter.PaymentStatus = &parsed
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	orders, meta, err := s.orders.ListOrders(ctx, filter, page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]oapi.OrderResponse, 0, len(orders))
	for _, ord := range orders {
		data = append(data, toOAPIOrder(ord))
	}

	return oapi.AdminListOrders200JSONResponse{
		Data: data,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateOrder cria um novo pedido interno via balcão, telefone ou WhatsApp.
func (s *Server) AdminCreateOrder(ctx context.Context, request oapi.AdminCreateOrderRequestObject) (oapi.AdminCreateOrderResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	origin, err := domain.ParseOrderOrigin(string(request.Body.Origin))
	if err != nil {
		return nil, err
	}
	orderType, err := domain.ParseOrderType(string(request.Body.Type))
	if err != nil {
		return nil, err
	}
	paymentMethod, err := domain.ParsePaymentMethod(string(request.Body.PaymentMethod))
	if err != nil {
		return nil, err
	}

	var customerID *uuid.UUID
	if request.Body.CustomerId != nil {
		id := uuid.UUID(*request.Body.CustomerId)
		customerID = &id
	}

	var deliveryFeeCents int64
	deliveryFeeSet := false
	if request.Body.DeliveryFeeCents != nil {
		deliveryFeeCents = *request.Body.DeliveryFeeCents
		deliveryFeeSet = true
	}
	var discountCents int64
	if request.Body.DiscountCents != nil {
		discountCents = *request.Body.DiscountCents
	}

	order, err := s.orders.CreateAdminOrder(ctx, actor.ID, service.CreateAdminOrderInput{
		Origin:           origin,
		Type:             orderType,
		CustomerID:       customerID,
		CustomerName:     request.Body.CustomerName,
		CustomerPhone:    derefString(request.Body.CustomerPhone),
		CustomerEmail:    derefString(request.Body.CustomerEmail),
		DeliveryAddress:  toDomainDeliveryAddress(request.Body.DeliveryAddress),
		PaymentMethod:    paymentMethod,
		ChangeForCents:   request.Body.ChangeForCents,
		DeliveryFeeCents: deliveryFeeCents,
		DeliveryFeeSet:   deliveryFeeSet,
		DiscountCents:    discountCents,
		Notes:            derefString(request.Body.Notes),
		ScheduledFor:     request.Body.ScheduledFor,
		Items:            toServiceOrderItemInputs(request.Body.Items),
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateOrder201JSONResponse(toOAPIOrder(*order)), nil
}

// AdminGetOrder retorna detalhes completos de um pedido pelo ID.
func (s *Server) AdminGetOrder(ctx context.Context, request oapi.AdminGetOrderRequestObject) (oapi.AdminGetOrderResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}

	order, err := s.orders.GetOrder(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetOrder200JSONResponse(toOAPIOrder(*order)), nil
}

// AdminUpdateOrderStatus avança o status de um pedido respeitando a máquina de estados e permissões do papel.
func (s *Server) AdminUpdateOrderStatus(ctx context.Context, request oapi.AdminUpdateOrderStatusRequestObject) (oapi.AdminUpdateOrderStatusResponseObject, error) {
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	targetStatus, err := domain.ParseOrderStatus(string(request.Body.Status))
	if err != nil {
		return nil, err
	}
	if targetStatus == domain.OrderStatusNew || targetStatus == domain.OrderStatusCancelled {
		return nil, domain.NewValidationError("Status de destino inválido para transição", map[string]any{
			"status": "utilize um status válido de avanço ou o endpoint de cancelamento",
		})
	}
	if !isRoleAllowedForOrderStatus(actor.Role, targetStatus) {
		return nil, domain.NewForbiddenError("Seu papel não possui permissão para alterar o pedido para este status")
	}
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}

	markPaid := false
	if request.Body.MarkPaid != nil {
		markPaid = *request.Body.MarkPaid
	}

	order, err := s.orders.UpdateOrderStatus(ctx, actor.ID, uuid.UUID(request.Id), service.UpdateOrderStatusInput{
		Status:   targetStatus,
		MarkPaid: markPaid,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateOrderStatus200JSONResponse(toOAPIOrder(*order)), nil
}

// AdminCancelOrder cancela um pedido não terminal liberando reserva ou estornando/descartando estoque.
func (s *Server) AdminCancelOrder(ctx context.Context, request oapi.AdminCancelOrderRequestObject) (oapi.AdminCancelOrderResponseObject, error) {
	if s.orders == nil {
		return nil, domain.NewInternalError("Serviço de pedidos não configurado", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	var input service.CancelOrderInput
	if request.Body != nil {
		input.Reason = derefString(request.Body.Reason)
		if request.Body.StockAction != nil {
			parsed, err := domain.ParseCancelStockAction(string(*request.Body.StockAction))
			if err != nil {
				return nil, err
			}
			input.StockAction = &parsed
		}
	}

	order, err := s.orders.CancelOrder(ctx, actor.ID, uuid.UUID(request.Id), input)
	if err != nil {
		return nil, err
	}

	return oapi.AdminCancelOrder200JSONResponse(toOAPIOrder(*order)), nil
}

func isRoleAllowedForOrderStatus(role domain.Role, target domain.OrderStatus) bool {
	switch role {
	case domain.RoleAdmin, domain.RoleAtendente:
		return target == domain.OrderStatusConfirmed ||
			target == domain.OrderStatusInPreparation ||
			target == domain.OrderStatusReady ||
			target == domain.OrderStatusOutForDelivery ||
			target == domain.OrderStatusDelivered ||
			target == domain.OrderStatusPickedUp
	case domain.RoleCozinha:
		return target == domain.OrderStatusInPreparation ||
			target == domain.OrderStatusReady
	case domain.RoleEntregador:
		return target == domain.OrderStatusOutForDelivery ||
			target == domain.OrderStatusDelivered
	default:
		return false
	}
}

func toOAPIOrder(o domain.Order) oapi.OrderResponse {
	items := make([]oapi.OrderItemResponse, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, oapi.OrderItemResponse{
			Id:                    it.ID,
			ProductId:             it.ProductID,
			ProductVariantId:      it.ProductVariantID,
			ProductName:           it.ProductNameSnapshot,
			VariantName:           it.VariantNameSnapshot,
			ServiceType:           oapi.ServiceType(it.ServiceTypeSnapshot),
			PriceCents:            it.PriceSnapshotCents,
			UnitCostSnapshotCents: it.UnitCostSnapshotCents,
			Quantity:              it.Quantity,
			LineTotalCents:        it.LineTotalCents(),
			Notes:                 it.Notes,
		})
	}

	var customerID *openapi_types.UUID
	if o.CustomerID != nil {
		id := openapi_types.UUID(*o.CustomerID)
		customerID = &id
	}
	var createdBy *openapi_types.UUID
	if o.CreatedBy != nil {
		id := openapi_types.UUID(*o.CreatedBy)
		createdBy = &id
	}

	return oapi.OrderResponse{
		Id:                   o.ID,
		OrderNumber:          o.OrderNumber,
		PublicToken:          o.PublicToken,
		CustomerId:           customerID,
		CustomerName:         o.CustomerName,
		CustomerPhone:        o.CustomerPhone,
		CustomerEmail:        o.CustomerEmail,
		DeliveryAddress:      toOAPIDeliveryAddress(o.DeliveryAddress),
		Origin:               oapi.OrderOrigin(o.Origin),
		Type:                 oapi.OrderType(o.Type),
		Status:               oapi.OrderStatus(o.Status),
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
		CreatedBy:            createdBy,
		ConfirmedAt:          o.ConfirmedAt,
		CancelledAt:          o.CancelledAt,
		Items:                items,
		LowStockAlerts:       toOAPIStockAlerts(o.LowStockAlerts),
		Payment:              toOAPIOrderPaymentSummary(o.Payment),
		Delivery:             toOAPIOrderDeliverySummary(o.Delivery),
		CreatedAt:            o.CreatedAt,
		UpdatedAt:            o.UpdatedAt,
	}
}
