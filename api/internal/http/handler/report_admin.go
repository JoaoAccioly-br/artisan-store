package handler

import (
	"context"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
)

// AdminGetSalesReport retorna o relatório consolidado de vendas por período e granularidade.
func (s *Server) AdminGetSalesReport(ctx context.Context, request oapi.AdminGetSalesReportRequestObject) (oapi.AdminGetSalesReportResponseObject, error) {
	if s.reports == nil {
		return nil, domain.NewInternalError("Serviço de relatórios não configurado", nil)
	}

	var granularity *string
	if request.Params.Granularity != nil {
		v := string(*request.Params.Granularity)
		granularity = &v
	}

	rep, err := s.reports.GetSalesReport(ctx, request.Params.From, request.Params.To, granularity)
	if err != nil {
		return nil, err
	}

	byMethod := make([]oapi.SalesPaymentMethodBreakdown, 0, len(rep.ByPaymentMethod))
	for _, m := range rep.ByPaymentMethod {
		byMethod = append(byMethod, oapi.SalesPaymentMethodBreakdown{
			PaymentMethod: oapi.PaymentMethod(m.PaymentMethod),
			OrderCount:    m.OrderCount,
			TotalCents:    m.TotalCents,
		})
	}

	byOrigin := make([]oapi.SalesOriginBreakdown, 0, len(rep.ByOrigin))
	for _, o := range rep.ByOrigin {
		byOrigin = append(byOrigin, oapi.SalesOriginBreakdown{
			Origin:     oapi.OrderOrigin(o.Origin),
			OrderCount: o.OrderCount,
			TotalCents: o.TotalCents,
		})
	}

	series := make([]oapi.SalesTimeSeriesPoint, 0, len(rep.Series))
	for _, pt := range rep.Series {
		series = append(series, oapi.SalesTimeSeriesPoint{
			Date:         pt.Date,
			OrderCount:   pt.OrderCount,
			RevenueCents: pt.RevenueCents,
		})
	}

	return oapi.AdminGetSalesReport200JSONResponse{
		Period:              toOAPIReportPeriod(rep.Period),
		Granularity:         oapi.ReportGranularity(rep.Granularity),
		TotalRevenueCents:   rep.TotalRevenueCents,
		SubtotalCents:       rep.SubtotalCents,
		DeliveryFeeCents:    rep.DeliveryFeeCents,
		DiscountCents:       rep.DiscountCents,
		OrderCount:          rep.OrderCount,
		AvgTicketCents:      rep.AvgTicketCents,
		CancelledCount:      rep.CancelledCount,
		CancelledTotalCents: rep.CancelledTotalCents,
		ByPaymentMethod:     byMethod,
		ByOrigin:            byOrigin,
		Series:              series,
	}, nil
}

// AdminGetTopProductsReport retorna o ranking de produtos e variações mais vendidos.
func (s *Server) AdminGetTopProductsReport(ctx context.Context, request oapi.AdminGetTopProductsReportRequestObject) (oapi.AdminGetTopProductsReportResponseObject, error) {
	if s.reports == nil {
		return nil, domain.NewInternalError("Serviço de relatórios não configurado", nil)
	}

	limit := 10
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}

	rep, err := s.reports.GetTopProductsReport(ctx, request.Params.From, request.Params.To, limit)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.TopProductReportItem, 0, len(rep.Items))
	for _, it := range rep.Items {
		items = append(items, oapi.TopProductReportItem{
			ProductId:        it.ProductID,
			ProductVariantId: it.ProductVariantID,
			ProductName:      it.ProductName,
			VariantName:      it.VariantName,
			QuantitySold:     it.QuantitySold,
			OrderCount:       it.OrderCount,
			RevenueCents:     it.RevenueCents,
		})
	}

	return oapi.AdminGetTopProductsReport200JSONResponse{
		Period: toOAPIReportPeriod(rep.Period),
		Items:  items,
	}, nil
}

// AdminGetMarginsReport retorna o relatório de margem bruta real baseado nos snapshots históricos.
func (s *Server) AdminGetMarginsReport(ctx context.Context, request oapi.AdminGetMarginsReportRequestObject) (oapi.AdminGetMarginsReportResponseObject, error) {
	if s.reports == nil {
		return nil, domain.NewInternalError("Serviço de relatórios não configurado", nil)
	}

	limit := 50
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}

	rep, err := s.reports.GetMarginsReport(ctx, request.Params.From, request.Params.To, limit)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.MarginReportItem, 0, len(rep.Items))
	for _, it := range rep.Items {
		items = append(items, oapi.MarginReportItem{
			ProductId:        it.ProductID,
			ProductVariantId: it.ProductVariantID,
			ProductName:      it.ProductName,
			VariantName:      it.VariantName,
			QuantitySold:     it.QuantitySold,
			RevenueCents:     it.RevenueCents,
			CostCents:        it.CostCents,
			GrossProfitCents: it.GrossProfitCents,
			MarginBps:        it.MarginBPS,
			MarginPercent:    it.MarginPercent,
		})
	}

	return oapi.AdminGetMarginsReport200JSONResponse{
		Period:           toOAPIReportPeriod(rep.Period),
		RevenueCents:     rep.RevenueCents,
		CostCents:        rep.CostCents,
		GrossProfitCents: rep.GrossProfitCents,
		MarginBps:        rep.MarginBPS,
		MarginPercent:    rep.MarginPercent,
		Items:            items,
	}, nil
}

// AdminGetStockReport retorna a posição atual e valoração do estoque e resumo de movimentações do período.
func (s *Server) AdminGetStockReport(ctx context.Context, request oapi.AdminGetStockReportRequestObject) (oapi.AdminGetStockReportResponseObject, error) {
	if s.reports == nil {
		return nil, domain.NewInternalError("Serviço de relatórios não configurado", nil)
	}

	rep, err := s.reports.GetStockReport(ctx, request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	materials := make([]oapi.StockMaterialPositionItem, 0, len(rep.Materials))
	for _, m := range rep.Materials {
		materials = append(materials, oapi.StockMaterialPositionItem{
			Id:             m.ID,
			Name:           m.Name,
			BaseUnit:       oapi.MaterialBaseUnit(m.BaseUnit),
			CurrentMilli:   m.CurrentMilli,
			ReservedMilli:  m.ReservedMilli,
			AvailableMilli: m.AvailableMilli,
			MinMilli:       m.MinMilli,
			ValuationCents: m.ValuationCents,
			LowStock:       m.LowStock,
		})
	}

	variants := make([]oapi.StockVariantPositionItem, 0, len(rep.Variants))
	for _, v := range rep.Variants {
		variants = append(variants, oapi.StockVariantPositionItem{
			Id:             v.ID,
			ProductId:      v.ProductID,
			ProductName:    v.ProductName,
			VariantName:    v.VariantName,
			CurrentStock:   v.CurrentStock,
			ReservedStock:  v.ReservedStock,
			AvailableStock: v.AvailableStock,
			MinStock:       v.MinStock,
			LowStock:       v.LowStock,
		})
	}

	return oapi.AdminGetStockReport200JSONResponse{
		Period:                      toOAPIReportPeriod(rep.Period),
		TotalActiveMaterials:        rep.TotalActiveMaterials,
		LowStockMaterialsCount:      rep.LowStockMaterialsCount,
		TotalMaterialValuationCents: rep.TotalMaterialValuationCents,
		Materials:                   materials,
		TotalActiveReadyVariants:    rep.TotalActiveReadyVariants,
		LowStockVariantsCount:       rep.LowStockVariantsCount,
		Variants:                    variants,
		PurchaseSpendCents:          rep.PurchaseSpendCents,
		LossCostCents:               rep.LossCostCents,
		ProductionBatchesCount:      rep.ProductionBatchesCount,
		ProductionUnitsProduced:     rep.ProductionUnitsProduced,
		ProductionMaterialCostCents: rep.ProductionMaterialCostCents,
	}, nil
}

func toOAPIReportPeriod(p domain.ReportPeriod) oapi.ReportPeriod {
	return oapi.ReportPeriod{
		From:     p.From,
		To:       p.To,
		Timezone: p.Timezone,
	}
}
