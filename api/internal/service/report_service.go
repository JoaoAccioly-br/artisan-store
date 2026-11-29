package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

const (
	storeTimezoneName       = "America/Sao_Paulo"
	defaultReportDays       = 30
	maxReportSpanDays       = 366
	defaultTopProductsLimit = 10
	maxTopProductsLimit     = 50
	defaultMarginsLimit     = 50
	maxMarginsLimit         = 100
)

// ReportService gera relatórios gerenciais de vendas, ranking, margem histórica real e estoque.
type ReportService struct {
	queries sqlc.Querier
	log     *slog.Logger
	nowFunc func() time.Time
	loc     *time.Location
}

// NewReportService constrói uma instância de ReportService validando suas dependências.
func NewReportService(pool *pgxpool.Pool, log *slog.Logger) (*ReportService, error) {
	if pool == nil {
		return nil, errors.New("report service requires database pool")
	}
	return newReportServiceWithQuerier(sqlc.New(pool), log), nil
}

func newReportServiceWithQuerier(queries sqlc.Querier, log *slog.Logger) *ReportService {
	if log == nil {
		log = slog.Default()
	}
	loc, err := time.LoadLocation(storeTimezoneName)
	if err != nil {
		loc = time.FixedZone(storeTimezoneName, -3*3600)
	}
	return &ReportService{
		queries: queries,
		log:     log,
		nowFunc: time.Now,
		loc:     loc,
	}
}

// GetSalesReport consolida faturamento, ticket médio, cancelamentos e quebras por pagamento, origem e série temporal.
func (s *ReportService) GetSalesReport(
	ctx context.Context,
	fromRaw, toRaw, granularityRaw *string,
) (*domain.SalesReport, error) {
	period, err := s.resolvePeriod(fromRaw, toRaw)
	if err != nil {
		return nil, err
	}

	granularity := domain.ReportGranularityDay
	if granularityRaw != nil && strings.TrimSpace(*granularityRaw) != "" {
		parsed, gErr := domain.ParseReportGranularity(*granularityRaw)
		if gErr != nil {
			return nil, gErr
		}
		granularity = parsed
	}

	summary, err := s.queries.GetSalesReportSummary(ctx, sqlc.GetSalesReportSummaryParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar resumo de vendas", err)
	}

	byMethodRows, err := s.queries.ListSalesByPaymentMethod(ctx, sqlc.ListSalesByPaymentMethodParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao agrupar vendas por forma de pagamento", err)
	}

	byOriginRows, err := s.queries.ListSalesByOrigin(ctx, sqlc.ListSalesByOriginParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao agrupar vendas por origem", err)
	}

	seriesRows, err := s.queries.ListSalesTimeSeries(ctx, sqlc.ListSalesTimeSeriesParams{
		Granularity: string(granularity),
		FromAt:      period.From,
		ToAt:        period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar série temporal de vendas", err)
	}

	var avgTicket int64
	if summary.OrderCount > 0 {
		avgTicket = summary.TotalRevenueCents / summary.OrderCount
	}

	byMethod := make([]domain.SalesPaymentMethodBreakdown, 0, len(byMethodRows))
	for _, r := range byMethodRows {
		byMethod = append(byMethod, domain.SalesPaymentMethodBreakdown{
			PaymentMethod: domain.PaymentMethod(r.PaymentMethod),
			OrderCount:    r.OrderCount,
			TotalCents:    r.TotalCents,
		})
	}

	byOrigin := make([]domain.SalesOriginBreakdown, 0, len(byOriginRows))
	for _, r := range byOriginRows {
		byOrigin = append(byOrigin, domain.SalesOriginBreakdown{
			Origin:     domain.OrderOrigin(r.Origin),
			OrderCount: r.OrderCount,
			TotalCents: r.TotalCents,
		})
	}

	series := make([]domain.SalesTimeSeriesPoint, 0, len(seriesRows))
	for _, r := range seriesRows {
		series = append(series, domain.SalesTimeSeriesPoint{
			Date:         r.BucketDate,
			OrderCount:   r.OrderCount,
			RevenueCents: r.RevenueCents,
		})
	}

	return &domain.SalesReport{
		Period:              period,
		Granularity:         granularity,
		TotalRevenueCents:   summary.TotalRevenueCents,
		SubtotalCents:       summary.SubtotalCents,
		DeliveryFeeCents:    summary.DeliveryFeeCents,
		DiscountCents:       summary.DiscountCents,
		OrderCount:          summary.OrderCount,
		AvgTicketCents:      avgTicket,
		CancelledCount:      summary.CancelledCount,
		CancelledTotalCents: summary.CancelledTotalCents,
		ByPaymentMethod:     byMethod,
		ByOrigin:            byOrigin,
		Series:              series,
	}, nil
}

// GetTopProductsReport retorna o ranking de produtos e variações mais vendidos no período.
func (s *ReportService) GetTopProductsReport(
	ctx context.Context,
	fromRaw, toRaw *string,
	limit int,
) (*domain.TopProductsReport, error) {
	period, err := s.resolvePeriod(fromRaw, toRaw)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = defaultTopProductsLimit
	}
	if limit > maxTopProductsLimit {
		return nil, domain.NewValidationError("Limite máximo para ranking de produtos é 50", map[string]any{
			"limit": "deve ser entre 1 e 50",
		})
	}

	rows, err := s.queries.ListTopProductsReport(ctx, sqlc.ListTopProductsReportParams{
		FromAt: period.From,
		ToAt:   period.To,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar ranking de produtos mais vendidos", err)
	}

	items := make([]domain.TopProductReportItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, domain.TopProductReportItem{
			ProductID:        r.ProductID,
			ProductVariantID: r.ProductVariantID,
			ProductName:      r.ProductName,
			VariantName:      r.VariantName,
			QuantitySold:     r.QuantitySold,
			OrderCount:       r.OrderCount,
			RevenueCents:     r.RevenueCents,
		})
	}

	return &domain.TopProductsReport{
		Period: period,
		Items:  items,
	}, nil
}

// GetMarginsReport calcula a margem bruta real histórica a partir dos snapshots dos itens de pedido.
func (s *ReportService) GetMarginsReport(
	ctx context.Context,
	fromRaw, toRaw *string,
	limit int,
) (*domain.MarginsReport, error) {
	period, err := s.resolvePeriod(fromRaw, toRaw)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = defaultMarginsLimit
	}
	if limit > maxMarginsLimit {
		return nil, domain.NewValidationError("Limite máximo para relatório de margens é 100", map[string]any{
			"limit": "deve ser entre 1 e 100",
		})
	}

	totals, err := s.queries.GetMarginsReportTotals(ctx, sqlc.GetMarginsReportTotalsParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao apurar totais de margem", err)
	}

	rows, err := s.queries.ListMarginsReport(ctx, sqlc.ListMarginsReportParams{
		FromAt: period.From,
		ToAt:   period.To,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao listar margens por variante", err)
	}

	items := make([]domain.MarginReportItem, 0, len(rows))
	for _, r := range rows {
		bps := domain.CalculateMarginBPS(r.RevenueCents, r.GrossProfitCents)
		items = append(items, domain.MarginReportItem{
			ProductID:        r.ProductID,
			ProductVariantID: r.ProductVariantID,
			ProductName:      r.ProductName,
			VariantName:      r.VariantName,
			QuantitySold:     r.QuantitySold,
			RevenueCents:     r.RevenueCents,
			CostCents:        r.CostCents,
			GrossProfitCents: r.GrossProfitCents,
			MarginBPS:        bps,
			MarginPercent:    domain.FormatBasisPointsPercent(bps),
		})
	}

	totalBPS := domain.CalculateMarginBPS(totals.RevenueCents, totals.GrossProfitCents)
	return &domain.MarginsReport{
		Period:           period,
		RevenueCents:     totals.RevenueCents,
		CostCents:        totals.CostCents,
		GrossProfitCents: totals.GrossProfitCents,
		MarginBPS:        totalBPS,
		MarginPercent:    domain.FormatBasisPointsPercent(totalBPS),
		Items:            items,
	}, nil
}

// GetStockReport retorna posição atual e valoração de insumos/variações junto ao resumo de movimentações do período.
func (s *ReportService) GetStockReport(ctx context.Context, fromRaw, toRaw *string) (*domain.StockReport, error) {
	period, err := s.resolvePeriod(fromRaw, toRaw)
	if err != nil {
		return nil, err
	}

	matRows, err := s.queries.ListActiveMaterialsForStockReport(ctx)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar posição de materiais", err)
	}

	materials := make([]domain.StockMaterialPositionItem, 0, len(matRows))
	var totalValuationCents int64
	lowMaterialsCount := 0
	for _, mr := range matRows {
		avail := mr.CurrentStockMilli - mr.ReservedStockMilli
		if avail < 0 {
			avail = 0
		}
		low := avail <= mr.MinStockMilli
		if low {
			lowMaterialsCount++
		}

		valMicro := domain.CalculateMaterialQuantityCostMicroCentsBig(mr.CurrentStockMilli, mr.AvgCostMicroCents)
		valCents, valErr := domain.MicroCentsToCentsRoundHalfUpBig(valMicro)
		if valErr != nil {
			return nil, domain.NewInternalError("Erro ao apurar valoração do material", valErr)
		}
		totalValuationCents += valCents

		materials = append(materials, domain.StockMaterialPositionItem{
			ID:             mr.ID,
			Name:           mr.Name,
			BaseUnit:       domain.MaterialBaseUnit(mr.BaseUnit),
			CurrentMilli:   mr.CurrentStockMilli,
			ReservedMilli:  mr.ReservedStockMilli,
			AvailableMilli: avail,
			MinMilli:       mr.MinStockMilli,
			ValuationCents: valCents,
			LowStock:       low,
		})
	}

	varRows, err := s.queries.ListActiveReadyVariantsForStockReport(ctx)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar posição de variações de pronta-entrega", err)
	}

	variants := make([]domain.StockVariantPositionItem, 0, len(varRows))
	lowVariantsCount := 0
	for _, vr := range varRows {
		avail := int(vr.CurrentStock - vr.ReservedStock)
		if avail < 0 {
			avail = 0
		}
		low := avail <= int(vr.MinStock)
		if low {
			lowVariantsCount++
		}
		variants = append(variants, domain.StockVariantPositionItem{
			ID:             vr.ID,
			ProductID:      vr.ProductID,
			ProductName:    vr.ProductName,
			VariantName:    vr.VariantName,
			CurrentStock:   int(vr.CurrentStock),
			ReservedStock:  int(vr.ReservedStock),
			AvailableStock: avail,
			MinStock:       int(vr.MinStock),
			LowStock:       low,
		})
	}

	movSummary, err := s.queries.GetStockMovementSummary(ctx, sqlc.GetStockMovementSummaryParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar resumo de movimentações de estoque", err)
	}

	batchSummary, err := s.queries.GetProductionBatchSummary(ctx, sqlc.GetProductionBatchSummaryParams{
		FromAt: period.From,
		ToAt:   period.To,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar resumo de lotes de produção", err)
	}

	return &domain.StockReport{
		Period:                      period,
		TotalActiveMaterials:        len(materials),
		LowStockMaterialsCount:      lowMaterialsCount,
		TotalMaterialValuationCents: totalValuationCents,
		Materials:                   materials,
		TotalActiveReadyVariants:    len(variants),
		LowStockVariantsCount:       lowVariantsCount,
		Variants:                    variants,
		PurchaseSpendCents:          movSummary.PurchaseSpendCents,
		LossCostCents:               movSummary.LossCostCents,
		ProductionBatchesCount:      batchSummary.BatchCount,
		ProductionUnitsProduced:     batchSummary.UnitsProduced,
		ProductionMaterialCostCents: batchSummary.TotalMaterialCostCents,
	}, nil
}

func (s *ReportService) resolvePeriod(fromRaw, toRaw *string) (domain.ReportPeriod, error) {
	nowLocal := s.nowFunc().In(s.loc)
	defaultTo := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 23, 59, 59, 999999999, s.loc)
	defaultFrom := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, s.loc).
		AddDate(0, 0, -(defaultReportDays - 1))

	from := defaultFrom
	to := defaultTo

	if fromRaw != nil && strings.TrimSpace(*fromRaw) != "" {
		parsed, err := parseReportDateTime(*fromRaw, s.loc, false)
		if err != nil {
			return domain.ReportPeriod{}, domain.NewValidationError("Parâmetro 'from' inválido", map[string]any{
				"from": "utilize YYYY-MM-DD ou RFC3339",
			})
		}
		from = parsed
	}

	if toRaw != nil && strings.TrimSpace(*toRaw) != "" {
		parsed, err := parseReportDateTime(*toRaw, s.loc, true)
		if err != nil {
			return domain.ReportPeriod{}, domain.NewValidationError("Parâmetro 'to' inválido", map[string]any{
				"to": "utilize YYYY-MM-DD ou RFC3339",
			})
		}
		to = parsed
	}

	if from.After(to) {
		return domain.ReportPeriod{}, domain.NewValidationError("Período inválido: data inicial posterior à final", map[string]any{
			"from": "deve ser anterior ou igual a to",
		})
	}
	if to.Sub(from) > maxReportSpanDays*24*time.Hour {
		return domain.ReportPeriod{}, domain.NewValidationError("Período excede o máximo permitido de 366 dias", map[string]any{
			"to": "intervalo máximo entre from e to é de 366 dias",
		})
	}

	return domain.ReportPeriod{
		From:     from.UTC(),
		To:       to.UTC(),
		Timezone: s.loc.String(),
	}, nil
}

func parseReportDateTime(raw string, loc *time.Location, endOfDay bool) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 10 {
		d, err := time.ParseInLocation("2006-01-02", trimmed, loc)
		if err != nil {
			return time.Time{}, err
		}
		if endOfDay {
			return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 999999999, loc), nil
		}
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc), nil
	}
	t, err := time.Parse(time.RFC3339Nano, trimmed)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}
