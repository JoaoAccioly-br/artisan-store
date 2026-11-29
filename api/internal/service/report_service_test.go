package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type fakeReportQuerier struct {
	sqlc.Querier
	salesSummary   sqlc.GetSalesReportSummaryRow
	byMethod       []sqlc.ListSalesByPaymentMethodRow
	byOrigin       []sqlc.ListSalesByOriginRow
	series         []sqlc.ListSalesTimeSeriesRow
	topProducts    []sqlc.ListTopProductsReportRow
	marginsTotals  sqlc.GetMarginsReportTotalsRow
	marginsItems   []sqlc.ListMarginsReportRow
	materials      []sqlc.ListActiveMaterialsForStockReportRow
	readyVariants  []sqlc.ListActiveReadyVariantsForStockReportRow
	movSummary     sqlc.GetStockMovementSummaryRow
	batchSummary   sqlc.GetProductionBatchSummaryRow
	capturedFromAt time.Time
	capturedToAt   time.Time
}

func (f *fakeReportQuerier) GetSalesReportSummary(_ context.Context, arg sqlc.GetSalesReportSummaryParams) (sqlc.GetSalesReportSummaryRow, error) {
	f.capturedFromAt = arg.FromAt
	f.capturedToAt = arg.ToAt
	return f.salesSummary, nil
}

func (f *fakeReportQuerier) ListSalesByPaymentMethod(_ context.Context, _ sqlc.ListSalesByPaymentMethodParams) ([]sqlc.ListSalesByPaymentMethodRow, error) {
	return f.byMethod, nil
}

func (f *fakeReportQuerier) ListSalesByOrigin(_ context.Context, _ sqlc.ListSalesByOriginParams) ([]sqlc.ListSalesByOriginRow, error) {
	return f.byOrigin, nil
}

func (f *fakeReportQuerier) ListSalesTimeSeries(_ context.Context, _ sqlc.ListSalesTimeSeriesParams) ([]sqlc.ListSalesTimeSeriesRow, error) {
	return f.series, nil
}

func (f *fakeReportQuerier) ListTopProductsReport(_ context.Context, _ sqlc.ListTopProductsReportParams) ([]sqlc.ListTopProductsReportRow, error) {
	return f.topProducts, nil
}

func (f *fakeReportQuerier) GetMarginsReportTotals(_ context.Context, _ sqlc.GetMarginsReportTotalsParams) (sqlc.GetMarginsReportTotalsRow, error) {
	return f.marginsTotals, nil
}

func (f *fakeReportQuerier) ListMarginsReport(_ context.Context, _ sqlc.ListMarginsReportParams) ([]sqlc.ListMarginsReportRow, error) {
	return f.marginsItems, nil
}

func (f *fakeReportQuerier) ListActiveMaterialsForStockReport(_ context.Context) ([]sqlc.ListActiveMaterialsForStockReportRow, error) {
	return f.materials, nil
}

func (f *fakeReportQuerier) ListActiveReadyVariantsForStockReport(_ context.Context) ([]sqlc.ListActiveReadyVariantsForStockReportRow, error) {
	return f.readyVariants, nil
}

func (f *fakeReportQuerier) GetStockMovementSummary(_ context.Context, _ sqlc.GetStockMovementSummaryParams) (sqlc.GetStockMovementSummaryRow, error) {
	return f.movSummary, nil
}

func (f *fakeReportQuerier) GetProductionBatchSummary(_ context.Context, _ sqlc.GetProductionBatchSummaryParams) (sqlc.GetProductionBatchSummaryRow, error) {
	return f.batchSummary, nil
}

func TestReportService_UnitEdgeCases(t *testing.T) {
	ctx := context.Background()

	t.Run("constructor requires non-nil pool", func(t *testing.T) {
		svc, err := NewReportService(nil, nil)
		assert.Nil(t, svc)
		require.Error(t, err)
	})

	t.Run("period resolution handles America/Sao_Paulo dates, defaults, reversed dates, and >366 day span", func(t *testing.T) {
		fq := &fakeReportQuerier{}
		svc := newReportServiceWithQuerier(fq, nil)
		svc.nowFunc = func() time.Time { return time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC) }

		rep, err := svc.GetSalesReport(ctx, nil, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, "America/Sao_Paulo", rep.Period.Timezone)
		assert.Equal(t, domain.ReportGranularityDay, rep.Granularity)
		assert.Equal(t, int64(0), rep.AvgTicketCents)

		// Date-only bounds converted from America/Sao_Paulo (-03:00) to UTC
		from := "2026-11-01"
		to := "2026-11-10"
		_, err = svc.GetSalesReport(ctx, &from, &to, nil)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2026, 11, 1, 3, 0, 0, 0, time.UTC), fq.capturedFromAt)

		// Inverted dates
		badFrom := "2026-11-20"
		badTo := "2026-11-10"
		_, err = svc.GetSalesReport(ctx, &badFrom, &badTo, nil)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		// > 366 days span
		longFrom := "2025-01-01"
		longTo := "2026-11-01"
		_, err = svc.GetSalesReport(ctx, &longFrom, &longTo, nil)
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		// Invalid granularity
		badGran := "hour"
		_, err = svc.GetSalesReport(ctx, nil, nil, &badGran)
		require.Error(t, err)
	})

	t.Run("computes avg ticket, margins basis points, and stock valuation with big.Int math", func(t *testing.T) {
		prodID := uuid.New()
		varID := uuid.New()
		matID := uuid.New()

		fq := &fakeReportQuerier{
			salesSummary: sqlc.GetSalesReportSummaryRow{
				TotalRevenueCents:   15000,
				SubtotalCents:       14000,
				DeliveryFeeCents:    1500,
				DiscountCents:       500,
				OrderCount:          2,
				CancelledCount:      1,
				CancelledTotalCents: 3000,
			},
			byMethod: []sqlc.ListSalesByPaymentMethodRow{
				{PaymentMethod: "pix_online", OrderCount: 2, TotalCents: 15000},
			},
			byOrigin: []sqlc.ListSalesByOriginRow{
				{Origin: "web", OrderCount: 2, TotalCents: 15000},
			},
			series: []sqlc.ListSalesTimeSeriesRow{
				{BucketDate: "2026-11-29", OrderCount: 2, RevenueCents: 15000},
			},
			topProducts: []sqlc.ListTopProductsReportRow{
				{ProductID: prodID, ProductVariantID: varID, ProductName: "Bolo", VariantName: "1kg", QuantitySold: 3, OrderCount: 2, RevenueCents: 15000},
			},
			marginsTotals: sqlc.GetMarginsReportTotalsRow{
				RevenueCents:     10000,
				CostCents:        4000,
				GrossProfitCents: 6000,
			},
			marginsItems: []sqlc.ListMarginsReportRow{
				{ProductID: prodID, ProductVariantID: varID, ProductName: "Bolo", VariantName: "1kg", QuantitySold: 2, RevenueCents: 10000, CostCents: 4000, GrossProfitCents: 6000},
			},
			materials: []sqlc.ListActiveMaterialsForStockReportRow{
				{
					ID:                 matID,
					Name:               "Chocolate",
					BaseUnit:           "g",
					CurrentStockMilli:  1_000_000, // 1000g
					ReservedStockMilli: 800_000,   // avail 200g <= min 300g -> low stock
					MinStockMilli:      300_000,
					AvgCostMicroCents:  10_000_000, // 10 cents/g -> valuation = 10000 cents
				},
			},
			readyVariants: []sqlc.ListActiveReadyVariantsForStockReportRow{
				{ID: varID, ProductID: prodID, ProductName: "Brigadeiro", VariantName: "6un", CurrentStock: 5, ReservedStock: 3, MinStock: 2},
			},
			movSummary: sqlc.GetStockMovementSummaryRow{
				PurchaseSpendCents: 25000,
				LossCostCents:      1200,
			},
			batchSummary: sqlc.GetProductionBatchSummaryRow{
				BatchCount:             3,
				UnitsProduced:          30,
				TotalMaterialCostCents: 9000,
			},
		}

		svc := newReportServiceWithQuerier(fq, nil)

		sales, err := svc.GetSalesReport(ctx, nil, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(7500), sales.AvgTicketCents)
		assert.Equal(t, int64(1), sales.CancelledCount)
		assert.Len(t, sales.ByPaymentMethod, 1)
		assert.Len(t, sales.Series, 1)

		// TopProducts limit > 50 rejected
		_, err = svc.GetTopProductsReport(ctx, nil, nil, 51)
		require.Error(t, err)

		top, err := svc.GetTopProductsReport(ctx, nil, nil, 0)
		require.NoError(t, err)
		require.Len(t, top.Items, 1)
		assert.Equal(t, int64(3), top.Items[0].QuantitySold)

		// Margins limit > 100 rejected
		_, err = svc.GetMarginsReport(ctx, nil, nil, 101)
		require.Error(t, err)

		margins, err := svc.GetMarginsReport(ctx, nil, nil, 0)
		require.NoError(t, err)
		assert.Equal(t, int64(6000), margins.MarginBPS)
		assert.Equal(t, "60.00", margins.MarginPercent)
		require.Len(t, margins.Items, 1)
		assert.Equal(t, "60.00", margins.Items[0].MarginPercent)

		stock, err := svc.GetStockReport(ctx, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, stock.TotalActiveMaterials)
		assert.Equal(t, 1, stock.LowStockMaterialsCount)
		assert.Equal(t, int64(10000), stock.TotalMaterialValuationCents)
		assert.Equal(t, 1, stock.LowStockVariantsCount)
		assert.Equal(t, int64(25000), stock.PurchaseSpendCents)
		assert.Equal(t, int64(1200), stock.LossCostCents)
		assert.Equal(t, int64(3), stock.ProductionBatchesCount)
	})
}
