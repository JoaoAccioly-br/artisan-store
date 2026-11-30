package handler_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type stubOrderUseCase struct {
	createPublicOrderFn func(ctx context.Context, idempotencyKey string, input service.CreatePublicOrderInput) (*domain.Order, bool, error)
	getPublicOrderFn    func(ctx context.Context, orderID uuid.UUID, token string) (*domain.Order, error)
	cancelPublicOrderFn func(ctx context.Context, orderID uuid.UUID, token, reason string) (*domain.Order, error)
	listOrdersFn        func(ctx context.Context, filter service.OrderListFilter, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error)
	createAdminOrderFn  func(ctx context.Context, actorID uuid.UUID, input service.CreateAdminOrderInput) (*domain.Order, error)
	getOrderFn          func(ctx context.Context, orderID uuid.UUID) (*domain.Order, error)
	updateOrderStatusFn func(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.UpdateOrderStatusInput) (*domain.Order, error)
	cancelOrderFn       func(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.CancelOrderInput) (*domain.Order, error)
}

func (s *stubOrderUseCase) CreatePublicOrder(ctx context.Context, idempotencyKey string, input service.CreatePublicOrderInput) (*domain.Order, bool, error) {
	if s.createPublicOrderFn != nil {
		return s.createPublicOrderFn(ctx, idempotencyKey, input)
	}
	return nil, false, nil
}

func (s *stubOrderUseCase) GetPublicOrder(ctx context.Context, orderID uuid.UUID, token string) (*domain.Order, error) {
	if s.getPublicOrderFn != nil {
		return s.getPublicOrderFn(ctx, orderID, token)
	}
	return nil, nil
}

func (s *stubOrderUseCase) CancelPublicOrder(ctx context.Context, orderID uuid.UUID, token, reason string) (*domain.Order, error) {
	if s.cancelPublicOrderFn != nil {
		return s.cancelPublicOrderFn(ctx, orderID, token, reason)
	}
	return nil, nil
}

func (s *stubOrderUseCase) ListOrders(ctx context.Context, filter service.OrderListFilter, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error) {
	if s.listOrdersFn != nil {
		return s.listOrdersFn(ctx, filter, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubOrderUseCase) CreateAdminOrder(ctx context.Context, actorID uuid.UUID, input service.CreateAdminOrderInput) (*domain.Order, error) {
	if s.createAdminOrderFn != nil {
		return s.createAdminOrderFn(ctx, actorID, input)
	}
	return nil, nil
}

func (s *stubOrderUseCase) GetOrder(ctx context.Context, orderID uuid.UUID) (*domain.Order, error) {
	if s.getOrderFn != nil {
		return s.getOrderFn(ctx, orderID)
	}
	return nil, nil
}

func (s *stubOrderUseCase) UpdateOrderStatus(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.UpdateOrderStatusInput) (*domain.Order, error) {
	if s.updateOrderStatusFn != nil {
		return s.updateOrderStatusFn(ctx, actorID, orderID, input)
	}
	return nil, nil
}

func (s *stubOrderUseCase) CancelOrder(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input service.CancelOrderInput) (*domain.Order, error) {
	if s.cancelOrderFn != nil {
		return s.cancelOrderFn(ctx, actorID, orderID, input)
	}
	return nil, nil
}

func sampleDomainOrder() domain.Order {
	now := time.Now().UTC().Truncate(time.Second)
	orderID := uuid.New()
	itemID := uuid.New()
	prodID := uuid.New()
	varID := uuid.New()
	actorID := uuid.New()
	exp := now.Add(15 * time.Minute)
	change := int64(10000)

	return domain.Order{
		ID:            orderID,
		OrderNumber:   1001,
		PublicToken:   "secret-tracking-token",
		CustomerName:  "Ana Souza",
		CustomerPhone: "11999998888",
		CustomerEmail: "ana@exemplo.com",
		DeliveryAddress: &domain.DeliveryAddress{
			Street:       "Rua das Flores",
			Number:       "123",
			Complement:   "Apto 42",
			Neighborhood: "Centro",
			City:         "São Paulo",
			State:        "SP",
			ZipCode:      "01001-000",
			Reference:    "Perto da praça",
		},
		Origin:               domain.OrderOriginWeb,
		Type:                 domain.OrderTypeDelivery,
		Status:               domain.OrderStatusNew,
		SubtotalCents:        5980,
		DeliveryFeeCents:     500,
		DiscountCents:        0,
		TotalCents:           6480,
		ChangeForCents:       &change,
		PaymentMethod:        domain.PaymentMethodPixOnline,
		PaymentStatus:        domain.PaymentStatusPending,
		Notes:                "Sem granulado",
		ReservationExpiresAt: &exp,
		CreatedBy:            &actorID,
		Items: []domain.OrderItem{
			{
				ID:                    itemID,
				OrderID:               orderID,
				ProductID:             prodID,
				ProductVariantID:      varID,
				ProductNameSnapshot:   "Brigadeiro Belga",
				VariantNameSnapshot:   "Caixa com 6",
				ServiceTypeSnapshot:   domain.ServiceTypeReadyStock,
				PriceSnapshotCents:    2990,
				UnitCostSnapshotCents: 1120,
				Quantity:              2,
				Notes:                 "Caprichar",
			},
		},
		LowStockAlerts: []domain.StockAlert{
			{
				TargetType: domain.StockTargetProductVariant,
				TargetID:   varID,
				Name:       "Brigadeiro Belga - Caixa com 6",
				Unit:       "un",
				Available:  3,
				MinStock:   5,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestPublicOrderHandlers(t *testing.T) {
	t.Run("PublicCreateOrder returns 201 on new order, 200 on replay and hides unit_cost_snapshot_cents", func(t *testing.T) {
		sample := sampleDomainOrder()
		varID := openapi_types.UUID(sample.Items[0].ProductVariantID)
		replayedFlag := false

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				createPublicOrderFn: func(_ context.Context, idempKey string, input service.CreatePublicOrderInput) (*domain.Order, bool, error) {
					assert.Equal(t, "idem-key-123456", idempKey)
					assert.Equal(t, domain.OrderTypeDelivery, input.Type)
					assert.Equal(t, domain.PaymentMethodPixOnline, input.PaymentMethod)
					assert.Equal(t, "Ana Souza", input.CustomerName)
					require.NotNil(t, input.DeliveryAddress)
					assert.Equal(t, "Rua das Flores", input.DeliveryAddress.Street)
					require.Len(t, input.Items, 1)
					assert.Equal(t, 2, input.Items[0].Quantity)
					return &sample, replayedFlag, nil
				},
			},
		})

		complement := "Apto 42"
		req := oapi.PublicCreateOrderRequestObject{
			Params: oapi.PublicCreateOrderParams{IdempotencyKey: "idem-key-123456"},
			Body: &oapi.PublicCreateOrderJSONRequestBody{
				Type:          oapi.Entrega,
				CustomerName:  "Ana Souza",
				CustomerPhone: "11999998888",
				PaymentMethod: oapi.PixOnline,
				DeliveryAddress: &oapi.OrderDeliveryAddress{
					Street:       "Rua das Flores",
					Number:       "123",
					Complement:   &complement,
					Neighborhood: "Centro",
					City:         "São Paulo",
					State:        "SP",
					ZipCode:      "01001-000",
				},
				Items: []oapi.CreateOrderItemRequest{
					{ProductVariantId: varID, Quantity: 2},
				},
			},
		}

		resp, err := srv.PublicCreateOrder(context.Background(), req)
		require.NoError(t, err)
		createdResp, ok := resp.(oapi.PublicCreateOrder201JSONResponse)
		require.True(t, ok)
		assert.Equal(t, int64(1001), createdResp.OrderNumber)
		assert.Equal(t, int64(6480), createdResp.TotalCents)

		raw, err := json.Marshal(oapi.PublicOrderResponse(createdResp))
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "unit_cost_snapshot_cents")

		replayedFlag = true
		resp2, err := srv.PublicCreateOrder(context.Background(), req)
		require.NoError(t, err)
		replayedResp, ok := resp2.(oapi.PublicCreateOrder200JSONResponse)
		require.True(t, ok)
		assert.Equal(t, sample.ID, replayedResp.Id)
	})

	t.Run("PublicCreateOrder validates nil service, nil body and invalid enums", func(t *testing.T) {
		unconfigured := handler.NewServer(handler.ServerDeps{})
		_, err := unconfigured.PublicCreateOrder(context.Background(), oapi.PublicCreateOrderRequestObject{})
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)

		srv := handler.NewServer(handler.ServerDeps{Orders: &stubOrderUseCase{}})
		_, err = srv.PublicCreateOrder(context.Background(), oapi.PublicCreateOrderRequestObject{})
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		_, err = srv.PublicCreateOrder(context.Background(), oapi.PublicCreateOrderRequestObject{
			Body: &oapi.PublicCreateOrderJSONRequestBody{
				Type:          oapi.OrderType("drone"),
				PaymentMethod: oapi.PixOnline,
			},
		})
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("PublicGetOrder passes orderID and token and handles error", func(t *testing.T) {
		sample := sampleDomainOrder()
		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				getPublicOrderFn: func(_ context.Context, orderID uuid.UUID, token string) (*domain.Order, error) {
					assert.Equal(t, sample.ID, orderID)
					if token != "valid-tok" {
						return nil, domain.NewForbiddenError("Token de acompanhamento inválido")
					}
					return &sample, nil
				},
			},
		})

		resp, err := srv.PublicGetOrder(context.Background(), oapi.PublicGetOrderRequestObject{
			Id:     openapi_types.UUID(sample.ID),
			Params: oapi.PublicGetOrderParams{Token: "valid-tok"},
		})
		require.NoError(t, err)
		okResp, ok := resp.(oapi.PublicGetOrder200JSONResponse)
		require.True(t, ok)
		assert.Equal(t, int64(1001), okResp.OrderNumber)

		_, err = srv.PublicGetOrder(context.Background(), oapi.PublicGetOrderRequestObject{
			Id:     openapi_types.UUID(sample.ID),
			Params: oapi.PublicGetOrderParams{Token: "wrong"},
		})
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeForbidden, domErr.Code)
	})

	t.Run("PublicCancelOrder forwards token and reason and propagates conflict/forbidden errors", func(t *testing.T) {
		sample := sampleDomainOrder()
		sample.Status = domain.OrderStatusCancelled
		sample.CancellationReason = "Desisti do pedido"

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				cancelPublicOrderFn: func(_ context.Context, orderID uuid.UUID, token, reason string) (*domain.Order, error) {
					assert.Equal(t, sample.ID, orderID)
					if token != "valid-tok-12345678" {
						return nil, domain.NewForbiddenError("Token de acompanhamento inválido")
					}
					if reason == "already-confirmed" {
						return nil, domain.NewConflictError("Pedido já confirmado")
					}
					assert.Equal(t, "Desisti do pedido", reason)
					return &sample, nil
				},
			},
		})

		reason := "Desisti do pedido"
		resp, err := srv.PublicCancelOrder(context.Background(), oapi.PublicCancelOrderRequestObject{
			Id:     openapi_types.UUID(sample.ID),
			Params: oapi.PublicCancelOrderParams{Token: "valid-tok-12345678"},
			Body:   &oapi.PublicCancelOrderJSONRequestBody{Reason: &reason},
		})
		require.NoError(t, err)
		okResp, ok := resp.(oapi.PublicCancelOrder200JSONResponse)
		require.True(t, ok)
		assert.Equal(t, oapi.OrderStatusCancelado, okResp.Status)
		assert.Equal(t, "Desisti do pedido", okResp.CancellationReason)

		_, err = srv.PublicCancelOrder(context.Background(), oapi.PublicCancelOrderRequestObject{
			Id:     openapi_types.UUID(sample.ID),
			Params: oapi.PublicCancelOrderParams{Token: "wrong-token-00000"},
		})
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeForbidden, domErr.Code)

		confirmedReason := "already-confirmed"
		_, err = srv.PublicCancelOrder(context.Background(), oapi.PublicCancelOrderRequestObject{
			Id:     openapi_types.UUID(sample.ID),
			Params: oapi.PublicCancelOrderParams{Token: "valid-tok-12345678"},
			Body:   &oapi.PublicCancelOrderJSONRequestBody{Reason: &confirmedReason},
		})
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)
	})
}
