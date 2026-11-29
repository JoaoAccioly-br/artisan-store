package domain

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Constantes de escala inteira para quantidades (milésimos) e custo unitário (micro-centavos).
const (
	MilliScale        int64 = 1_000
	MicroCentsPerCent int64 = 1_000_000
	BasisPointsScale  int64 = 10_000
)

// MaterialBaseUnit identifica a unidade canônica persistida no estoque de um insumo.
type MaterialBaseUnit string

// Unidades base suportadas em estoque de materiais.
const (
	BaseUnitGram  MaterialBaseUnit = "g"
	BaseUnitML    MaterialBaseUnit = "ml"
	BaseUnitUnity MaterialBaseUnit = "un"
)

// IsValid informa se a unidade base é suportada.
func (u MaterialBaseUnit) IsValid() bool {
	return u == BaseUnitGram || u == BaseUnitML || u == BaseUnitUnity
}

// MaterialInputUnit aceita unidades de entrada convertíveis para a unidade base.
type MaterialInputUnit string

// Unidades aceitas em cadastros, receitas e movimentações.
const (
	InputUnitGram     MaterialInputUnit = "g"
	InputUnitKilogram MaterialInputUnit = "kg"
	InputUnitML       MaterialInputUnit = "ml"
	InputUnitLiter    MaterialInputUnit = "l"
	InputUnitUnity    MaterialInputUnit = "un"
)

// ParseInputUnit converte e valida uma unidade de entrada.
func ParseInputUnit(raw string) (MaterialInputUnit, error) {
	u := MaterialInputUnit(strings.ToLower(strings.TrimSpace(raw)))
	switch u {
	case InputUnitGram, InputUnitKilogram, InputUnitML, InputUnitLiter, InputUnitUnity:
		return u, nil
	default:
		return "", NewValidationError(fmt.Sprintf("Unidade inválida: %q", raw), map[string]any{
			"unit": "deve ser uma de: g, kg, ml, l, un",
		})
	}
}

// ToBase retorna a unidade base equivalente e o fator multiplicador inteiro.
func (u MaterialInputUnit) ToBase() (MaterialBaseUnit, int64, bool) {
	switch u {
	case InputUnitGram:
		return BaseUnitGram, 1, true
	case InputUnitKilogram:
		return BaseUnitGram, 1000, true
	case InputUnitML:
		return BaseUnitML, 1, true
	case InputUnitLiter:
		return BaseUnitML, 1000, true
	case InputUnitUnity:
		return BaseUnitUnity, 1, true
	default:
		return "", 0, false
	}
}

// ConvertMilliToBase converte uma quantidade em milésimos da unidade de entrada para milésimos da unidade base esperada.
func ConvertMilliToBase(inputUnit MaterialInputUnit, expectedBase MaterialBaseUnit, qtyMilli int64) (int64, error) {
	if qtyMilli < 0 {
		return 0, NewValidationError("Quantidade não pode ser negativa", map[string]any{
			"quantity": "deve ser maior ou igual a zero",
		})
	}

	targetBase, factor, ok := inputUnit.ToBase()
	if !ok {
		return 0, NewValidationError("Unidade informada é inválida", map[string]any{
			"unit": "deve ser g, kg, ml, l ou un",
		})
	}
	if expectedBase != "" && targetBase != expectedBase {
		return 0, NewValidationError(
			fmt.Sprintf("Unidade %q incompatível com a unidade base %q do material", inputUnit, expectedBase),
			map[string]any{
				"unit": fmt.Sprintf("informe uma unidade compatível com %s", expectedBase),
			},
		)
	}
	if qtyMilli > math.MaxInt64/factor {
		return 0, NewValidationError("Quantidade excede o limite máximo suportado", map[string]any{
			"quantity": "valor excede o limite suportado na unidade base",
		})
	}
	return qtyMilli * factor, nil
}

// StockTargetType indica se uma movimentação de estoque afeta um insumo ou uma variante pronta-entrega.
type StockTargetType string

// Alvos possíveis de movimentação e alerta de estoque.
const (
	StockTargetMaterial       StockTargetType = "material"
	StockTargetProductVariant StockTargetType = "product_variant"
)

// IsValid informa se o tipo de alvo de estoque é válido.
func (t StockTargetType) IsValid() bool {
	return t == StockTargetMaterial || t == StockTargetProductVariant
}

// ParseStockTargetType converte e valida um StockTargetType.
func ParseStockTargetType(raw string) (StockTargetType, error) {
	t := StockTargetType(strings.ToLower(strings.TrimSpace(raw)))
	if !t.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Tipo de alvo inválido: %q", raw), map[string]any{
			"target_type": "deve ser material ou product_variant",
		})
	}
	return t, nil
}

// StockMovementType identifica a natureza de uma movimentação no razão de estoque.
type StockMovementType string

// Tipos de movimentação de estoque suportados pelo sistema.
const (
	MovementPurchaseIn         StockMovementType = "entrada_compra"
	MovementProductionOut      StockMovementType = "saida_producao"
	MovementProductionIn       StockMovementType = "entrada_producao"
	MovementOrderOut           StockMovementType = "saida_pedido"
	MovementCancellationRefund StockMovementType = "estorno_cancelamento"
	MovementAdjustment         StockMovementType = "ajuste"
	MovementLoss               StockMovementType = "perda"
)

// IsValid informa se o tipo de movimentação é suportado.
func (m StockMovementType) IsValid() bool {
	switch m {
	case MovementPurchaseIn,
		MovementProductionOut,
		MovementProductionIn,
		MovementOrderOut,
		MovementCancellationRefund,
		MovementAdjustment,
		MovementLoss:
		return true
	default:
		return false
	}
}

// ParseStockMovementType converte e valida um StockMovementType.
func ParseStockMovementType(raw string) (StockMovementType, error) {
	m := StockMovementType(strings.ToLower(strings.TrimSpace(raw)))
	if !m.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Tipo de movimentação inválido: %q", raw), map[string]any{
			"movement_type": "tipo de movimentação desconhecido",
		})
	}
	return m, nil
}

// AdjustmentDirection define o sentido de um ajuste manual de inventário.
type AdjustmentDirection string

// Direções válidas para ajuste manual.
const (
	AdjustmentDirectionIn  AdjustmentDirection = "in"
	AdjustmentDirectionOut AdjustmentDirection = "out"
)

// Supplier representa um fornecedor de insumos.
type Supplier struct {
	ID          uuid.UUID
	Name        string
	ContactName string
	Phone       string
	Email       string
	Notes       string
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Material representa um insumo controlado em milésimos da unidade base.
type Material struct {
	ID                 uuid.UUID
	SupplierID         *uuid.UUID
	Name               string
	BaseUnit           MaterialBaseUnit
	CurrentStockMilli  int64
	ReservedStockMilli int64
	MinStockMilli      int64
	AvgCostMicroCents  int64
	Active             bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// AvailableStockMilli retorna o saldo disponível para consumo/reserva sem invadir reservas.
func (m Material) AvailableStockMilli() int64 {
	avail := m.CurrentStockMilli - m.ReservedStockMilli
	if avail < 0 {
		return 0
	}
	return avail
}

// IsLowStock informa se o saldo disponível está menor ou igual ao estoque mínimo configurado.
func (m Material) IsLowStock() bool {
	return m.AvailableStockMilli() <= m.MinStockMilli
}

// AvgUnitCostCents retorna o custo médio arredondado em centavos por 1 unidade base.
func (m Material) AvgUnitCostCents() int64 {
	return MicroCentsToCentsRoundHalfUp(m.AvgCostMicroCents)
}

// RecipeItem representa um ingrediente dentro da ficha técnica de uma variante.
type RecipeItem struct {
	ID                uuid.UUID
	RecipeID          uuid.UUID
	MaterialID        uuid.UUID
	MaterialName      string
	BaseUnit          MaterialBaseUnit
	QuantityMilli     int64
	AvgCostMicroCents int64
	ItemCostCents     int64
	SortOrder         int
}

// Recipe representa a ficha técnica de uma variante com cálculo de custo e margem.
type Recipe struct {
	ID                   uuid.UUID
	ProductID            uuid.UUID
	ProductName          string
	ProductVariantID     uuid.UUID
	VariantName          string
	VariantPriceCents    int64
	YieldUnits           int
	Notes                string
	BatchCostCents       int64
	UnitCostCents        int64
	EstimatedMarginCents int64
	EstimatedMarginBps   int64
	SuggestedPriceCents  *int64
	Items                []RecipeItem
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// ProductionBatch registra a produção de um lote que consome insumos e incrementa estoque da variante.
type ProductionBatch struct {
	ID                     uuid.UUID
	ProductID              uuid.UUID
	ProductName            string
	ProductVariantID       uuid.UUID
	VariantName            string
	QuantityProduced       int
	TotalMaterialCostCents int64
	Notes                  string
	ProducedBy             uuid.UUID
	ProducedByName         string
	LowStockAlerts         []StockAlert
	CreatedAt              time.Time
}

// StockMovement representa uma entrada imutável do razão de movimentação de estoque.
type StockMovement struct {
	ID                uuid.UUID
	TargetType        StockTargetType
	TargetID          uuid.UUID
	MovementType      StockMovementType
	QuantityDelta     int64
	BalanceAfter      int64
	UnitCostCents     *int64
	TotalCostCents    *int64
	Reason            string
	OrderID           *uuid.UUID
	ProductionBatchID *uuid.UUID
	CreatedBy         *uuid.UUID
	CreatedByName     string
	CreatedAt         time.Time
}

// StockAlert sinaliza um material ou variante com saldo disponível igual ou inferior ao mínimo.
type StockAlert struct {
	TargetType StockTargetType `json:"target_type"`
	TargetID   uuid.UUID       `json:"target_id"`
	Name       string          `json:"name"`
	Unit       string          `json:"unit"`
	Available  int64           `json:"available"`
	MinStock   int64           `json:"min_stock"`
}

// MicroCentsToCentsRoundHalfUp converte micro-centavos para centavos com arredondamento half-up exato.
func MicroCentsToCentsRoundHalfUp(micros int64) int64 {
	if micros <= 0 {
		return 0
	}
	res := divRoundHalfUpBig(big.NewInt(micros), big.NewInt(MicroCentsPerCent))
	if !res.IsInt64() {
		return math.MaxInt64
	}
	return res.Int64()
}

// MicroCentsToCentsRoundHalfUpBig converte um total arbitrário em micro-centavos para centavos sem risco de overflow silencioso.
func MicroCentsToCentsRoundHalfUpBig(micros *big.Int) (int64, error) {
	if micros == nil || micros.Sign() <= 0 {
		return 0, nil
	}
	res := divRoundHalfUpBig(micros, big.NewInt(MicroCentsPerCent))
	if !res.IsInt64() {
		return 0, NewValidationError("Custo total calculado excede o limite suportado", nil)
	}
	return res.Int64(), nil
}

// CalculateBatchUnitCostCentsBig calcula o custo unitário em centavos a partir do custo total em micro-centavos e quantidade produzida.
func CalculateBatchUnitCostCentsBig(totalMicros *big.Int, quantityProduced int) (int64, error) {
	if quantityProduced <= 0 {
		return 0, NewValidationError("Quantidade produzida deve ser positiva", nil)
	}
	if totalMicros == nil || totalMicros.Sign() <= 0 {
		return 0, nil
	}
	unitMicros := divRoundHalfUpBig(totalMicros, big.NewInt(int64(quantityProduced)))
	unitCents := divRoundHalfUpBig(unitMicros, big.NewInt(MicroCentsPerCent))
	if !unitCents.IsInt64() {
		return 0, NewValidationError("Custo unitário calculado excede o limite suportado", nil)
	}
	return unitCents.Int64(), nil
}

// CalculateWeightedAvgCostMicroCents recalcula o custo médio ponderado em micro-centavos por unidade base após uma compra.
// Fórmula exata sem float: (Q_m * C_u + T_cents * 10^9) / (Q_m + P_m).
func CalculateWeightedAvgCostMicroCents(currentStockMilli, currentAvgCostMicroCents, addedStockMilli, purchaseTotalCostCents int64) (int64, error) {
	if addedStockMilli <= 0 {
		return 0, NewValidationError("Quantidade adicionada deve ser positiva", nil)
	}
	if purchaseTotalCostCents < 0 {
		return 0, NewValidationError("Custo total não pode ser negativo", nil)
	}
	if currentStockMilli < 0 {
		currentStockMilli = 0
	}
	if currentAvgCostMicroCents < 0 {
		currentAvgCostMicroCents = 0
	}

	// Valor do estoque existente escalado por MilliScale: currentStockMilli * currentAvgCostMicroCents
	existingScaled := new(big.Int).Mul(big.NewInt(currentStockMilli), big.NewInt(currentAvgCostMicroCents))
	// Valor da nova compra escalado por MilliScale: purchaseTotalCostCents * MicroCentsPerCent * MilliScale (10^9)
	addedScaleFactor := new(big.Int).Mul(big.NewInt(MicroCentsPerCent), big.NewInt(MilliScale))
	addedScaled := new(big.Int).Mul(big.NewInt(purchaseTotalCostCents), addedScaleFactor)

	numerator := new(big.Int).Add(existingScaled, addedScaled)
	denominator := new(big.Int).Add(big.NewInt(currentStockMilli), big.NewInt(addedStockMilli))

	avg := divRoundHalfUpBig(numerator, denominator)
	if !avg.IsInt64() {
		return 0, NewValidationError("Custo médio calculado excede o limite máximo suportado", nil)
	}
	return avg.Int64(), nil
}

// CalculateMaterialQuantityCostMicroCentsBig calcula o custo exato em micro-centavos de qtyMilli como *big.Int.
func CalculateMaterialQuantityCostMicroCentsBig(qtyMilli, avgCostMicroCents int64) *big.Int {
	if qtyMilli <= 0 || avgCostMicroCents <= 0 {
		return big.NewInt(0)
	}
	num := new(big.Int).Mul(big.NewInt(qtyMilli), big.NewInt(avgCostMicroCents))
	return divRoundHalfUpBig(num, big.NewInt(MilliScale))
}

// CalculateMaterialQuantityCostMicroCents calcula o custo em micro-centavos de qtyMilli considerando o custo médio por unidade base.
func CalculateMaterialQuantityCostMicroCents(qtyMilli, avgCostMicroCents int64) int64 {
	res := CalculateMaterialQuantityCostMicroCentsBig(qtyMilli, avgCostMicroCents)
	if !res.IsInt64() {
		return math.MaxInt64
	}
	return res.Int64()
}

// CalculateBatchMaterialConsumptionMilli calcula a quantidade necessária (arredondada para cima em milésimos)
// para produzir quantityProduced unidades dado o rendimento base da receita.
func CalculateBatchMaterialConsumptionMilli(recipeItemQtyMilli int64, quantityProduced, yieldUnits int) (int64, error) {
	if recipeItemQtyMilli <= 0 || quantityProduced <= 0 || yieldUnits <= 0 {
		return 0, NewValidationError("Parâmetros inválidos para cálculo de consumo do lote", nil)
	}
	num := new(big.Int).Mul(big.NewInt(recipeItemQtyMilli), big.NewInt(int64(quantityProduced)))
	den := big.NewInt(int64(yieldUnits))
	// Divisão inteira teto (ceil): (num + den - 1) / den
	ceilNum := new(big.Int).Add(num, new(big.Int).Sub(den, big.NewInt(1)))
	req := new(big.Int).Quo(ceilNum, den)
	if !req.IsInt64() || req.Int64() <= 0 {
		return 0, NewValidationError("Quantidade calculada de insumo excede o limite suportado", nil)
	}
	return req.Int64(), nil
}

// CalculateRecipeCosts calcula custo total da receita, custo unitário e margem sobre o preço da variante.
func CalculateRecipeCosts(items []RecipeItem, yieldUnits int, variantPriceCents int64, targetMarginBps *int64) (
	itemCostsCents []int64,
	batchCostCents int64,
	unitCostCents int64,
	marginCents int64,
	marginBps int64,
	suggestedPriceCents *int64,
	err error,
) {
	if yieldUnits <= 0 {
		return nil, 0, 0, 0, 0, nil, NewValidationError("Rendimento da receita deve ser positivo", nil)
	}

	itemCostsCents = make([]int64, len(items))
	totalMicros := big.NewInt(0)
	for i, it := range items {
		itemMicros := CalculateMaterialQuantityCostMicroCentsBig(it.QuantityMilli, it.AvgCostMicroCents)
		totalMicros.Add(totalMicros, itemMicros)

		itemCents := divRoundHalfUpBig(itemMicros, big.NewInt(MicroCentsPerCent))
		if itemCents.IsInt64() {
			itemCostsCents[i] = itemCents.Int64()
		} else {
			itemCostsCents[i] = math.MaxInt64
		}
	}

	batchCostCents, err = MicroCentsToCentsRoundHalfUpBig(totalMicros)
	if err != nil {
		return nil, 0, 0, 0, 0, nil, NewValidationError("Custo total da receita excede o limite suportado", nil)
	}

	unitCostCents, err = CalculateBatchUnitCostCentsBig(totalMicros, yieldUnits)
	if err != nil {
		return nil, 0, 0, 0, 0, nil, NewValidationError("Custo unitário da receita excede o limite suportado", nil)
	}

	marginCents = variantPriceCents - unitCostCents
	if variantPriceCents > 0 {
		num := new(big.Int).Mul(big.NewInt(marginCents), big.NewInt(BasisPointsScale))
		bpsBig := divRoundHalfUpSignedBig(num, big.NewInt(variantPriceCents))
		if bpsBig.IsInt64() {
			marginBps = bpsBig.Int64()
		}
	}

	if targetMarginBps != nil {
		bps := *targetMarginBps
		if bps < 0 || bps >= BasisPointsScale {
			return nil, 0, 0, 0, 0, nil, NewValidationError("Margem alvo deve estar entre 0 e 9999 basis points", map[string]any{
				"target_margin_bps": "informe um valor entre 0 e 9999 (ex.: 5000 = 50%)",
			})
		}
		den := BasisPointsScale - bps
		num := new(big.Int).Mul(big.NewInt(unitCostCents), big.NewInt(BasisPointsScale))
		suggestedBig := divRoundHalfUpBig(num, big.NewInt(den))
		if !suggestedBig.IsInt64() {
			return nil, 0, 0, 0, 0, nil, NewValidationError("Preço sugerido excede o limite suportado", nil)
		}
		val := suggestedBig.Int64()
		suggestedPriceCents = &val
	}

	return itemCostsCents, batchCostCents, unitCostCents, marginCents, marginBps, suggestedPriceCents, nil
}

func divRoundHalfUpBig(num, den *big.Int) *big.Int {
	half := new(big.Int).Rsh(den, 1)
	adjusted := new(big.Int).Add(num, half)
	return new(big.Int).Quo(adjusted, den)
}

func divRoundHalfUpSignedBig(num, den *big.Int) *big.Int {
	if num.Sign() >= 0 {
		return divRoundHalfUpBig(num, den)
	}
	absNum := new(big.Int).Neg(num)
	res := divRoundHalfUpBig(absNum, den)
	return res.Neg(res)
}
