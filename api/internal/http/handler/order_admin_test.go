package handler_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

func TestAdminOrderHandlers(t *testing.T) {
	t.Run("AdminListOrders parses filters, pagination and maps unit_cost_snapshot_cents", func(t *testing.T) {
		sample := sampleDomainOrder()
		from := time.Now().UTC().Add(-2 * time.Hour)
		to := time.Now().UTC()
		status := oapi.OrderStatusNovo
		origin := oapi.OrderOriginWeb
		pm := oapi.PixOnline
		ps := oapi.PaymentStatusPendente
		page := 2
		pageSize := 10

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				listOrdersFn: func(_ context.Context, filter service.OrderListFilter, p, psSize int) ([]domain.Order, domain.PaginationMeta, error) {
					require.NotNil(t, filter.Status)
					assert.Equal(t, domain.OrderStatusNew, *filter.Status)
					require.NotNil(t, filter.Origin)
					assert.Equal(t, domain.OrderOriginWeb, *filter.Origin)
					require.NotNil(t, filter.PaymentMethod)
					assert.Equal(t, domain.PaymentMethodPixOnline, *filter.PaymentMethod)
					require.NotNil(t, filter.PaymentStatus)
					assert.Equal(t, domain.PaymentStatusPending, *filter.PaymentStatus)
					assert.Equal(t, &from, filter.From)
					assert.Equal(t, &to, filter.To)
					assert.Equal(t, 2, p)
					assert.Equal(t, 10, psSize)
					return []domain.Order{sample}, domain.PaginationMeta{
						Page:       2,
						PageSize:   10,
						TotalItems: 11,
						TotalPages: 2,
					}, nil
				},
			},
		})

		resp, err := srv.AdminListOrders(context.Background(), oapi.AdminListOrdersRequestObject{
			Params: oapi.AdminListOrdersParams{
				Page:          &page,
				PageSize:      &pageSize,
				Status:        &status,
				Origin:        &origin,
				PaymentMethod: &pm,
				PaymentStatus: &ps,
				From:          &from,
				To:            &to,
			},
		})
		require.NoError(t, err)

		listResp, ok := resp.(oapi.AdminListOrders200JSONResponse)
		require.True(t, ok)
		require.Len(t, listResp.Data, 1)
		assert.Equal(t, int64(1120), listResp.Data[0].Items[0].UnitCostSnapshotCents)
		assert.Len(t, listResp.Data[0].LowStockAlerts, 1)
		assert.Equal(t, int64(11), listResp.Meta.TotalItems)
	})

	t.Run("AdminCreateOrder extracts authenticated actor and creates counter order", func(t *testing.T) {
		sample := sampleDomainOrder()
		sample.Origin = domain.OrderOriginCounter
		actorID := uuid.New()
		fee := int64(500)
		disc := int64(200)

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				createAdminOrderFn: func(_ context.Context, gotActor uuid.UUID, input service.CreateAdminOrderInput) (*domain.Order, error) {
					assert.Equal(t, actorID, gotActor)
					assert.Equal(t, domain.OrderOriginCounter, input.Origin)
					assert.Equal(t, domain.OrderTypePickup, input.Type)
					assert.Equal(t, int64(500), input.DeliveryFeeCents)
					assert.Equal(t, int64(200), input.DiscountCents)
					return &sample, nil
				},
			},
		})

		ctx := middleware.ContextWithAuthenticatedUser(context.Background(), middleware.AuthenticatedUser{
			ID:   actorID,
			Role: domain.RoleAtendente,
		})
		resp, err := srv.AdminCreateOrder(ctx, oapi.AdminCreateOrderRequestObject{
			Body: &oapi.AdminCreateOrderJSONRequestBody{
				Origin:           oapi.AdminOrderOriginBalcao,
				Type:             oapi.Retirada,
				CustomerName:     "Cliente Balcão",
				PaymentMethod:    oapi.PagamentoRetirada,
				DeliveryFeeCents: &fee,
				DiscountCents:    &disc,
				Items: []oapi.CreateOrderItemRequest{
					{ProductVariantId: openapi_types.UUID(uuid.New()), Quantity: 1},
				},
			},
		})
		require.NoError(t, err)
		createdResp, ok := resp.(oapi.AdminCreateOrder201JSONResponse)
		require.True(t, ok)
		assert.Equal(t, oapi.OrderOriginBalcao, createdResp.Origin)

		// Sem usuário autenticado no contexto -> 401
		_, err = srv.AdminCreateOrder(context.Background(), oapi.AdminCreateOrderRequestObject{
			Body: &oapi.AdminCreateOrderJSONRequestBody{
				Origin: oapi.AdminOrderOriginBalcao,
				Type:   oapi.Retirada,
			},
		})
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeUnauthorized, domErr.Code)
	})

	t.Run("AdminGetOrder returns order details", func(t *testing.T) {
		sample := sampleDomainOrder()
		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				getOrderFn: func(_ context.Context, orderID uuid.UUID) (*domain.Order, error) {
					assert.Equal(t, sample.ID, orderID)
					return &sample, nil
				},
			},
		})

		resp, err := srv.AdminGetOrder(context.Background(), oapi.AdminGetOrderRequestObject{
			Id: openapi_types.UUID(sample.ID),
		})
		require.NoError(t, err)
		getResp, ok := resp.(oapi.AdminGetOrder200JSONResponse)
		require.True(t, ok)
		assert.Equal(t, sample.ID, getResp.Id)
	})

	t.Run("AdminUpdateOrderStatus enforces role-scoped transitions", func(t *testing.T) {
		sample := sampleDomainOrder()
		var called bool

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				updateOrderStatusFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID, input service.UpdateOrderStatusInput) (*domain.Order, error) {
					called = true
					updated := sample
					updated.Status = input.Status
					if input.MarkPaid {
						updated.PaymentStatus = domain.PaymentStatusPaid
					}
					return &updated, nil
				},
			},
		})

		cases := []struct {
			name        string
			role        domain.Role
			target      oapi.OrderTransitionTargetStatus
			markPaid    bool
			expectAllow bool
		}{
			{name: "admin confirm", role: domain.RoleAdmin, target: oapi.OrderTransitionTargetStatusConfirmado, markPaid: true, expectAllow: true},
			{name: "atendente pickup", role: domain.RoleAtendente, target: oapi.OrderTransitionTargetStatusRetirado, expectAllow: true},
			{name: "cozinha in prep", role: domain.RoleCozinha, target: oapi.OrderTransitionTargetStatusEmPreparo, expectAllow: true},
			{name: "cozinha ready", role: domain.RoleCozinha, target: oapi.OrderTransitionTargetStatusPronto, expectAllow: true},
			{name: "cozinha cannot confirm", role: domain.RoleCozinha, target: oapi.OrderTransitionTargetStatusConfirmado, expectAllow: false},
			{name: "cozinha cannot deliver", role: domain.RoleCozinha, target: oapi.OrderTransitionTargetStatusSaiuParaEntrega, expectAllow: false},
			{name: "entregador out for delivery", role: domain.RoleEntregador, target: oapi.OrderTransitionTargetStatusSaiuParaEntrega, expectAllow: true},
			{name: "entregador delivered", role: domain.RoleEntregador, target: oapi.OrderTransitionTargetStatusEntregue, markPaid: true, expectAllow: true},
			{name: "entregador cannot confirm", role: domain.RoleEntregador, target: oapi.OrderTransitionTargetStatusConfirmado, expectAllow: false},
			{name: "entregador cannot prepare", role: domain.RoleEntregador, target: oapi.OrderTransitionTargetStatusEmPreparo, expectAllow: false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				called = false
				ctx := middleware.ContextWithAuthenticatedUser(context.Background(), middleware.AuthenticatedUser{
					ID:   uuid.New(),
					Role: tc.role,
				})
				markPaid := tc.markPaid
				resp, err := srv.AdminUpdateOrderStatus(ctx, oapi.AdminUpdateOrderStatusRequestObject{
					Id: openapi_types.UUID(sample.ID),
					Body: &oapi.AdminUpdateOrderStatusJSONRequestBody{
						Status:   tc.target,
						MarkPaid: &markPaid,
					},
				})

				if tc.expectAllow {
					require.NoError(t, err)
					assert.True(t, called)
					okResp, ok := resp.(oapi.AdminUpdateOrderStatus200JSONResponse)
					require.True(t, ok)
					assert.Equal(t, string(tc.target), string(okResp.Status))
				} else {
					require.Error(t, err)
					assert.False(t, called, "service must not be called for disallowed role transition")
					domErr, ok := domain.AsDomainError(err)
					require.True(t, ok)
					assert.Equal(t, domain.CodeForbidden, domErr.Code)
				}
			})
		}
	})

	t.Run("AdminCancelOrder passes reason and stock_action", func(t *testing.T) {
		sample := sampleDomainOrder()
		sample.Status = domain.OrderStatusCancelled
		reason := "Cliente desistiu"
		action := oapi.Loss

		srv := handler.NewServer(handler.ServerDeps{
			Orders: &stubOrderUseCase{
				cancelOrderFn: func(_ context.Context, _ uuid.UUID, orderID uuid.UUID, input service.CancelOrderInput) (*domain.Order, error) {
					assert.Equal(t, sample.ID, orderID)
					assert.Equal(t, "Cliente desistiu", input.Reason)
					require.NotNil(t, input.StockAction)
					assert.Equal(t, domain.CancelStockActionLoss, *input.StockAction)
					return &sample, nil
				},
			},
		})

		ctx := middleware.ContextWithAuthenticatedUser(context.Background(), middleware.AuthenticatedUser{
			ID:   uuid.New(),
			Role: domain.RoleAdmin,
		})
		resp, err := srv.AdminCancelOrder(ctx, oapi.AdminCancelOrderRequestObject{
			Id: openapi_types.UUID(sample.ID),
			Body: &oapi.AdminCancelOrderJSONRequestBody{
				Reason:      &reason,
				StockAction: &action,
			},
		})
		require.NoError(t, err)
		cancelResp, ok := resp.(oapi.AdminCancelOrder200JSONResponse)
		require.True(t, ok)
		assert.Equal(t, oapi.OrderStatusCancelado, cancelResp.Status)
	})
}
