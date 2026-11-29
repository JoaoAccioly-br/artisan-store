package handler_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type stubDeliveryUseCase struct {
	quoteDeliveryFn        func(ctx context.Context, zipCode, neighborhood string) (*domain.DeliveryQuote, error)
	listDeliveryZonesFn    func(ctx context.Context, active *bool, page, pageSize int) ([]domain.DeliveryZone, domain.PaginationMeta, error)
	getDeliveryZoneFn      func(ctx context.Context, zoneID uuid.UUID) (*domain.DeliveryZone, error)
	createDeliveryZoneFn   func(ctx context.Context, input service.CreateDeliveryZoneInput) (*domain.DeliveryZone, error)
	updateDeliveryZoneFn   func(ctx context.Context, zoneID uuid.UUID, input service.UpdateDeliveryZoneInput) (*domain.DeliveryZone, error)
	deleteDeliveryZoneFn   func(ctx context.Context, zoneID uuid.UUID) error
	listDeliveriesFn       func(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, filter service.DeliveryListFilter, page, pageSize int) ([]domain.Delivery, domain.PaginationMeta, error)
	getDeliveryFn          func(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID) (*domain.Delivery, error)
	assignDeliveryDriverFn func(ctx context.Context, deliveryID, driverID uuid.UUID) (*domain.Delivery, error)
	updateDeliveryStatusFn func(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID, input service.UpdateDeliveryStatusInput) (*domain.Delivery, error)
}

func (s *stubDeliveryUseCase) QuoteDelivery(ctx context.Context, zipCode, neighborhood string) (*domain.DeliveryQuote, error) {
	if s.quoteDeliveryFn != nil {
		return s.quoteDeliveryFn(ctx, zipCode, neighborhood)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) ListDeliveryZones(ctx context.Context, active *bool, page, pageSize int) ([]domain.DeliveryZone, domain.PaginationMeta, error) {
	if s.listDeliveryZonesFn != nil {
		return s.listDeliveryZonesFn(ctx, active, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubDeliveryUseCase) GetDeliveryZone(ctx context.Context, zoneID uuid.UUID) (*domain.DeliveryZone, error) {
	if s.getDeliveryZoneFn != nil {
		return s.getDeliveryZoneFn(ctx, zoneID)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) CreateDeliveryZone(ctx context.Context, input service.CreateDeliveryZoneInput) (*domain.DeliveryZone, error) {
	if s.createDeliveryZoneFn != nil {
		return s.createDeliveryZoneFn(ctx, input)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) UpdateDeliveryZone(ctx context.Context, zoneID uuid.UUID, input service.UpdateDeliveryZoneInput) (*domain.DeliveryZone, error) {
	if s.updateDeliveryZoneFn != nil {
		return s.updateDeliveryZoneFn(ctx, zoneID, input)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) DeleteDeliveryZone(ctx context.Context, zoneID uuid.UUID) error {
	if s.deleteDeliveryZoneFn != nil {
		return s.deleteDeliveryZoneFn(ctx, zoneID)
	}
	return nil
}

func (s *stubDeliveryUseCase) ListDeliveries(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, filter service.DeliveryListFilter, page, pageSize int) ([]domain.Delivery, domain.PaginationMeta, error) {
	if s.listDeliveriesFn != nil {
		return s.listDeliveriesFn(ctx, actorID, actorRole, filter, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubDeliveryUseCase) GetDelivery(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID) (*domain.Delivery, error) {
	if s.getDeliveryFn != nil {
		return s.getDeliveryFn(ctx, actorID, actorRole, deliveryID)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) AssignDeliveryDriver(ctx context.Context, deliveryID, driverID uuid.UUID) (*domain.Delivery, error) {
	if s.assignDeliveryDriverFn != nil {
		return s.assignDeliveryDriverFn(ctx, deliveryID, driverID)
	}
	return nil, nil
}

func (s *stubDeliveryUseCase) UpdateDeliveryStatus(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, deliveryID uuid.UUID, input service.UpdateDeliveryStatusInput) (*domain.Delivery, error) {
	if s.updateDeliveryStatusFn != nil {
		return s.updateDeliveryStatusFn(ctx, actorID, actorRole, deliveryID, input)
	}
	return nil, nil
}

func TestDeliveryHandlers(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	zoneID := uuid.New()
	deliveryID := uuid.New()
	orderID := uuid.New()
	driverID := uuid.New()

	t.Run("public quote validates nil body and maps error/success", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{
			Deliveries: &stubDeliveryUseCase{
				quoteDeliveryFn: func(_ context.Context, zip, neigh string) (*domain.DeliveryQuote, error) {
					if zip == "99999000" {
						return nil, domain.NewDeliveryZoneNotCoveredError("Fora da área", nil)
					}
					assert.Equal(t, "01001000", zip)
					assert.Equal(t, "Centro", neigh)
					return &domain.DeliveryQuote{ZoneID: zoneID, Neighborhood: "Centro", FeeCents: 600, EstimatedMinutes: 30}, nil
				},
			},
		})

		_, err := srv.PublicQuoteDelivery(context.Background(), oapi.PublicQuoteDeliveryRequestObject{Body: nil})
		require.Error(t, err)

		zip := "01001000"
		neigh := "Centro"
		resp, err := srv.PublicQuoteDelivery(context.Background(), oapi.PublicQuoteDeliveryRequestObject{
			Body: &oapi.PublicQuoteDeliveryJSONRequestBody{ZipCode: &zip, Neighborhood: &neigh},
		})
		require.NoError(t, err)
		okResp := resp.(oapi.PublicQuoteDelivery200JSONResponse)
		assert.Equal(t, int64(600), okResp.FeeCents)
		assert.Equal(t, 30, okResp.EstimatedMinutes)

		badZip := "99999000"
		_, err = srv.PublicQuoteDelivery(context.Background(), oapi.PublicQuoteDeliveryRequestObject{
			Body: &oapi.PublicQuoteDeliveryJSONRequestBody{ZipCode: &badZip},
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)
		assert.Equal(t, "DELIVERY_ZONE_NOT_COVERED", domErr.Details["reason"])
	})

	t.Run("admin delivery endpoints require authenticated user context and forward actor role", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{
			Deliveries: &stubDeliveryUseCase{
				listDeliveriesFn: func(_ context.Context, actorID uuid.UUID, actorRole domain.Role, filter service.DeliveryListFilter, _, _ int) ([]domain.Delivery, domain.PaginationMeta, error) {
					assert.Equal(t, driverID, actorID)
					assert.Equal(t, domain.RoleEntregador, actorRole)
					require.NotNil(t, filter.Status)
					assert.Equal(t, domain.DeliveryStatusAssigned, *filter.Status)
					return []domain.Delivery{{
						ID: deliveryID, OrderID: orderID, OrderNumber: 12, CustomerName: "Ana", CustomerPhone: "11999998888",
						PaymentMethod: domain.PaymentMethodCashDelivery, PaymentStatus: domain.PaymentStatusPending, TotalCents: 3000,
						DriverID: &driverID, Status: domain.DeliveryStatusAssigned, CreatedAt: now, UpdatedAt: now,
					}}, domain.NewPaginationMeta(1, 20, 1), nil
				},
				updateDeliveryStatusFn: func(_ context.Context, actorID uuid.UUID, actorRole domain.Role, delID uuid.UUID, in service.UpdateDeliveryStatusInput) (*domain.Delivery, error) {
					assert.Equal(t, driverID, actorID)
					assert.Equal(t, domain.RoleEntregador, actorRole)
					assert.Equal(t, deliveryID, delID)
					assert.Equal(t, domain.DeliveryStatusFailed, in.Status)
					assert.Equal(t, "Ausente", in.FailureReason)
					return &domain.Delivery{
						ID: deliveryID, OrderID: orderID, OrderNumber: 12, CustomerName: "Ana", CustomerPhone: "11999998888",
						PaymentMethod: domain.PaymentMethodCashDelivery, PaymentStatus: domain.PaymentStatusPending, TotalCents: 3000,
						DriverID: &driverID, Status: domain.DeliveryStatusFailed, FailureReason: "Ausente", CreatedAt: now, UpdatedAt: now,
					}, nil
				},
			},
		})

		// Sem usuário autenticado -> 401
		_, err := srv.AdminListDeliveries(context.Background(), oapi.AdminListDeliveriesRequestObject{})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeUnauthorized, domErr.Code)

		ctx := middleware.ContextWithAuthenticatedUser(context.Background(), middleware.AuthenticatedUser{
			ID: driverID, Email: "driver@doceria.com", Role: domain.RoleEntregador,
		})
		st := oapi.DeliveryStatusAtribuida
		listResp, err := srv.AdminListDeliveries(ctx, oapi.AdminListDeliveriesRequestObject{
			Params: oapi.AdminListDeliveriesParams{Status: &st},
		})
		require.NoError(t, err)
		assert.Len(t, listResp.(oapi.AdminListDeliveries200JSONResponse).Data, 1)

		reason := "Ausente"
		updResp, err := srv.AdminUpdateDeliveryStatus(ctx, oapi.AdminUpdateDeliveryStatusRequestObject{
			Id: deliveryID,
			Body: &oapi.AdminUpdateDeliveryStatusJSONRequestBody{
				Status:        oapi.DeliveryStatusFalhou,
				FailureReason: &reason,
			},
		})
		require.NoError(t, err)
		assert.Equal(t, oapi.DeliveryStatusFalhou, updResp.(oapi.AdminUpdateDeliveryStatus200JSONResponse).Status)
		assert.Equal(t, "Ausente", updResp.(oapi.AdminUpdateDeliveryStatus200JSONResponse).FailureReason)
	})
}
