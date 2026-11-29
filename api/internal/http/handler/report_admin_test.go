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
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
)

type stubReportUseCase struct {
	getSalesReportFn       func(ctx context.Context, fromRaw, toRaw, granularityRaw *string) (*domain.SalesReport, error)
	getTopProductsReportFn func(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.TopProductsReport, error)
	getMarginsReportFn     func(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.MarginsReport, error)
	getStockReportFn       func(ctx context.Context, fromRaw, toRaw *string) (*domain.StockReport, error)
}

func (s *stubReportUseCase) GetSalesReport(ctx context.Context, fromRaw, toRaw, granularityRaw *string) (*domain.SalesReport, error) {
	if s.getSalesReportFn != nil {
		return s.getSalesReportFn(ctx, fromRaw, toRaw, granularityRaw)
	}
	return nil, nil
}

func (s *stubReportUseCase) GetTopProductsReport(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.TopProductsReport, error) {
	if s.getTopProductsReportFn != nil {
		return s.getTopProductsReportFn(ctx, fromRaw, toRaw, limit)
	}
	return nil, nil
}

func (s *stubReportUseCase) GetMarginsReport(ctx context.Context, fromRaw, toRaw *string, limit int) (*domain.MarginsReport, error) {
	if s.getMarginsReportFn != nil {
		return s.getMarginsReportFn(ctx, fromRaw, toRaw, limit)
	}
	return nil, nil
}

func (s *stubReportUseCase) GetStockReport(ctx context.Context, fromRaw, toRaw *string) (*domain.StockReport, error) {
	if s.getStockReportFn != nil {
		return s.getStockReportFn(ctx, fromRaw, toRaw)
	}
	return nil, nil
}

func TestReportAdminHandlers(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	period := domain.ReportPeriod{From: now.Add(-24 * time.Hour), To: now, Timezone: "America/Sao_Paulo"}
	prodID := uuid.New()
	varID := uuid.New()

	t.Run("nil dependency returns internal error", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{})
		for _, call := range []func() error{
			func() error {
				_, e := srv.AdminGetSalesReport(context.Background(), oapi.AdminGetSalesReportRequestObject{})
				return e
			},
			func() error {
				_, e := srv.AdminGetTopProductsReport(context.Background(), oapi.AdminGetTopProductsReportRequestObject{})
				return e
			},
			func() error {
				_, e := srv.AdminGetMarginsReport(context.Background(), oapi.AdminGetMarginsReportRequestObject{})
				return e
			},
			func() error {
				_, e := srv.AdminGetStockReport(context.Background(), oapi.AdminGetStockReportRequestObject{})
				return e
			},
		} {
			err := call()
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeInternal, domErr.Code)
		}
	})

	t.Run("maps sales, top-products, margins, and stock responses", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{
			Reports: &stubReportUseCase{
				getSalesReportFn: func(_ context.Context, _, _, g *string) (*domain.SalesReport, error) {
					require.NotNil(t, g)
					assert.Equal(t, "week", *g)
					return &domain.SalesReport{
						Period: period, Granularity: domain.ReportGranularityWeek, TotalRevenueCents: 5000, OrderCount: 2, AvgTicketCents: 2500,
						ByPaymentMethod: []domain.SalesPaymentMethodBreakdown{{PaymentMethod: domain.PaymentMethodPixOnline, OrderCount: 2, TotalCents: 5000}},
						ByOrigin:        []domain.SalesOriginBreakdown{{Origin: domain.OrderOriginWeb, OrderCount: 2, TotalCents: 5000}},
						Series:          []domain.SalesTimeSeriesPoint{{Date: "2026-11-23", OrderCount: 2, RevenueCents: 5000}},
					}, nil
				},
				getTopProductsReportFn: func(_ context.Context, _, _ *string, limit int) (*domain.TopProductsReport, error) {
					assert.Equal(t, 5, limit)
					return &domain.TopProductsReport{
						Period: period,
						Items:  []domain.TopProductReportItem{{ProductID: prodID, ProductVariantID: varID, ProductName: "Trufa", VariantName: "Un", QuantitySold: 10, OrderCount: 4, RevenueCents: 8000}},
					}, nil
				},
				getMarginsReportFn: func(_ context.Context, _, _ *string, limit int) (*domain.MarginsReport, error) {
					assert.Equal(t, 50, limit)
					return &domain.MarginsReport{
						Period: period, RevenueCents: 8000, CostCents: 3000, GrossProfitCents: 5000, MarginBPS: 6250, MarginPercent: "62.50",
						Items: []domain.MarginReportItem{{ProductID: prodID, ProductVariantID: varID, ProductName: "Trufa", VariantName: "Un", QuantitySold: 10, RevenueCents: 8000, CostCents: 3000, GrossProfitCents: 5000, MarginBPS: 6250, MarginPercent: "62.50"}},
					}, nil
				},
				getStockReportFn: func(_ context.Context, _, _ *string) (*domain.StockReport, error) {
					return &domain.StockReport{
						Period: period, TotalActiveMaterials: 1, LowStockMaterialsCount: 1, TotalMaterialValuationCents: 2000,
						Materials: []domain.StockMaterialPositionItem{{ID: uuid.New(), Name: "Cacau", BaseUnit: domain.BaseUnitGram, CurrentMilli: 100, ReservedMilli: 50, AvailableMilli: 50, MinMilli: 100, ValuationCents: 2000, LowStock: true}},
					}, nil
				},
			},
		})

		gran := oapi.Week
		salesResp, err := srv.AdminGetSalesReport(context.Background(), oapi.AdminGetSalesReportRequestObject{
			Params: oapi.AdminGetSalesReportParams{Granularity: &gran},
		})
		require.NoError(t, err)
		assert.Equal(t, int64(5000), salesResp.(oapi.AdminGetSalesReport200JSONResponse).TotalRevenueCents)

		lim := 5
		topResp, err := srv.AdminGetTopProductsReport(context.Background(), oapi.AdminGetTopProductsReportRequestObject{
			Params: oapi.AdminGetTopProductsReportParams{Limit: &lim},
		})
		require.NoError(t, err)
		assert.Len(t, topResp.(oapi.AdminGetTopProductsReport200JSONResponse).Items, 1)

		marginsResp, err := srv.AdminGetMarginsReport(context.Background(), oapi.AdminGetMarginsReportRequestObject{})
		require.NoError(t, err)
		assert.Equal(t, "62.50", marginsResp.(oapi.AdminGetMarginsReport200JSONResponse).MarginPercent)

		stockResp, err := srv.AdminGetStockReport(context.Background(), oapi.AdminGetStockReportRequestObject{})
		require.NoError(t, err)
		assert.Equal(t, 1, stockResp.(oapi.AdminGetStockReport200JSONResponse).LowStockMaterialsCount)
	})
}
