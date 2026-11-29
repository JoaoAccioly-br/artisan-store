package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ReportGranularity define o agrupamento temporal de séries em relatórios.
type ReportGranularity string

// Granularidades aceitas nos relatórios de vendas.
const (
	ReportGranularityDay   ReportGranularity = "day"
	ReportGranularityWeek  ReportGranularity = "week"
	ReportGranularityMonth ReportGranularity = "month"
)

// IsValid informa se a granularidade é suportada.
func (g ReportGranularity) IsValid() bool {
	return g == ReportGranularityDay || g == ReportGranularityWeek || g == ReportGranularityMonth
}

// ParseReportGranularity converte e valida uma string para ReportGranularity.
func ParseReportGranularity(raw string) (ReportGranularity, error) {
	g := ReportGranularity(strings.ToLower(strings.TrimSpace(raw)))
	if !g.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Granularidade de relatório inválida: %q", raw), map[string]any{
			"granularity": "deve ser day, week ou month",
		})
	}
	return g, nil
}

// ReportPeriod descreve a janela temporal efetiva de um relatório.
type ReportPeriod struct {
	From     time.Time
	To       time.Time
	Timezone string
}

// SalesPaymentMethodBreakdown agrega pedidos e receita por forma de pagamento.
type SalesPaymentMethodBreakdown struct {
	PaymentMethod PaymentMethod
	OrderCount    int64
	TotalCents    int64
}

// SalesOriginBreakdown agrega pedidos e receita por canal de origem.
type SalesOriginBreakdown struct {
	Origin     OrderOrigin
	OrderCount int64
	TotalCents int64
}

// SalesTimeSeriesPoint representa um ponto temporal agregado no fuso da loja.
type SalesTimeSeriesPoint struct {
	Date         string
	OrderCount   int64
	RevenueCents int64
}

// SalesReport consolida faturamento, ticket médio, cancelamentos e quebras analíticas.
type SalesReport struct {
	Period              ReportPeriod
	Granularity         ReportGranularity
	TotalRevenueCents   int64
	SubtotalCents       int64
	DeliveryFeeCents    int64
	DiscountCents       int64
	OrderCount          int64
	AvgTicketCents      int64
	CancelledCount      int64
	CancelledTotalCents int64
	ByPaymentMethod     []SalesPaymentMethodBreakdown
	ByOrigin            []SalesOriginBreakdown
	Series              []SalesTimeSeriesPoint
}

// TopProductReportItem representa uma variante no ranking de itens mais vendidos.
type TopProductReportItem struct {
	ProductID        uuid.UUID
	ProductVariantID uuid.UUID
	ProductName      string
	VariantName      string
	QuantitySold     int64
	OrderCount       int64
	RevenueCents     int64
}

// TopProductsReport agrupa o ranking de produtos/variações mais vendidos no período.
type TopProductsReport struct {
	Period ReportPeriod
	Items  []TopProductReportItem
}

// MarginReportItem representa a lucratividade bruta histórica de uma variante.
type MarginReportItem struct {
	ProductID        uuid.UUID
	ProductVariantID uuid.UUID
	ProductName      string
	VariantName      string
	QuantitySold     int64
	RevenueCents     int64
	CostCents        int64
	GrossProfitCents int64
	MarginBPS        int64
	MarginPercent    string
}

// MarginsReport consolida a margem bruta real calculada a partir dos snapshots dos pedidos.
type MarginsReport struct {
	Period           ReportPeriod
	RevenueCents     int64
	CostCents        int64
	GrossProfitCents int64
	MarginBPS        int64
	MarginPercent    string
	Items            []MarginReportItem
}

// StockMaterialPositionItem representa a posição atual e valoração de um material ativo.
type StockMaterialPositionItem struct {
	ID             uuid.UUID
	Name           string
	BaseUnit       MaterialBaseUnit
	CurrentMilli   int64
	ReservedMilli  int64
	AvailableMilli int64
	MinMilli       int64
	ValuationCents int64
	LowStock       bool
}

// StockVariantPositionItem representa a posição atual de uma variante de pronta-entrega ativa.
type StockVariantPositionItem struct {
	ID             uuid.UUID
	ProductID      uuid.UUID
	ProductName    string
	VariantName    string
	CurrentStock   int
	ReservedStock  int
	AvailableStock int
	MinStock       int
	LowStock       bool
}

// StockReport consolida posição atual de estoque, valoração e resumo de movimentações no período.
type StockReport struct {
	Period                      ReportPeriod
	TotalActiveMaterials        int
	LowStockMaterialsCount      int
	TotalMaterialValuationCents int64
	Materials                   []StockMaterialPositionItem
	TotalActiveReadyVariants    int
	LowStockVariantsCount       int
	Variants                    []StockVariantPositionItem
	PurchaseSpendCents          int64
	LossCostCents               int64
	ProductionBatchesCount      int64
	ProductionUnitsProduced     int64
	ProductionMaterialCostCents int64
}

// CalculateMarginBPS calcula a margem em basis points (10000 bps = 100.00%) com arredondamento half-up sem floats.
func CalculateMarginBPS(revenueCents, grossProfitCents int64) int64 {
	if revenueCents <= 0 {
		return 0
	}
	num := grossProfitCents * 10000
	if num >= 0 {
		return (num + revenueCents/2) / revenueCents
	}
	return (num - revenueCents/2) / revenueCents
}

// FormatBasisPointsPercent formata basis points inteiros como string percentual com duas casas (ex.: 4250 -> "42.50").
func FormatBasisPointsPercent(bps int64) string {
	sign := ""
	if bps < 0 {
		sign = "-"
		bps = -bps
	}
	return fmt.Sprintf("%s%d.%02d", sign, bps/100, bps%100)
}
