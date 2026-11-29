package handler

import (
	"context"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
)

func notImplementedOrderEndpoint() error {
	return &domain.Error{
		Code:    domain.CodeServiceUnavailable,
		Message: "Endpoint de pedidos ainda não conectado (Stage 2)",
	}
}

// PublicCreateOrder stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) PublicCreateOrder(context.Context, oapi.PublicCreateOrderRequestObject) (oapi.PublicCreateOrderResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// PublicGetOrder stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) PublicGetOrder(context.Context, oapi.PublicGetOrderRequestObject) (oapi.PublicGetOrderResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminListOrders stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminListOrders(context.Context, oapi.AdminListOrdersRequestObject) (oapi.AdminListOrdersResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminCreateOrder stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminCreateOrder(context.Context, oapi.AdminCreateOrderRequestObject) (oapi.AdminCreateOrderResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminStreamOrders stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminStreamOrders(context.Context, oapi.AdminStreamOrdersRequestObject) (oapi.AdminStreamOrdersResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminGetOrder stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminGetOrder(context.Context, oapi.AdminGetOrderRequestObject) (oapi.AdminGetOrderResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminUpdateOrderStatus stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminUpdateOrderStatus(context.Context, oapi.AdminUpdateOrderStatusRequestObject) (oapi.AdminUpdateOrderStatusResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}

// AdminCancelOrder stub temporário de Stage 1 (substituído no Stage 2).
func (s *Server) AdminCancelOrder(context.Context, oapi.AdminCancelOrderRequestObject) (oapi.AdminCancelOrderResponseObject, error) {
	return nil, notImplementedOrderEndpoint()
}
