package domain_test

import (
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

func TestInventoryEnumsAndParsers(t *testing.T) {
	t.Run("MaterialBaseUnit IsValid", func(t *testing.T) {
		assert.True(t, domain.BaseUnitGram.IsValid())
		assert.True(t, domain.BaseUnitML.IsValid())
		assert.True(t, domain.BaseUnitUnity.IsValid())
		assert.False(t, domain.MaterialBaseUnit("kg").IsValid())
		assert.False(t, domain.MaterialBaseUnit("").IsValid())
	})

	t.Run("ParseInputUnit", func(t *testing.T) {
		valid := []struct {
			raw  string
			want domain.MaterialInputUnit
		}{
			{raw: "g", want: domain.InputUnitGram},
			{raw: "  KG ", want: domain.InputUnitKilogram},
			{raw: "Ml", want: domain.InputUnitML},
			{raw: " L ", want: domain.InputUnitLiter},
			{raw: "UN", want: domain.InputUnitUnity},
		}
		for _, tc := range valid {
			got, err := domain.ParseInputUnit(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		}

		for _, invalid := range []string{"", "mg", "oz", "caixa"} {
			_, err := domain.ParseInputUnit(invalid)
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeValidation, domErr.Code)
			assert.Contains(t, domErr.Details, "unit")
		}
	})

	t.Run("MaterialInputUnit ToBase", func(t *testing.T) {
		base, factor, ok := domain.MaterialInputUnit("unknown").ToBase()
		assert.False(t, ok)
		assert.Equal(t, domain.MaterialBaseUnit(""), base)
		assert.Zero(t, factor)
	})

	t.Run("StockTargetType", func(t *testing.T) {
		assert.True(t, domain.StockTargetMaterial.IsValid())
		assert.True(t, domain.StockTargetProductVariant.IsValid())
		assert.False(t, domain.StockTargetType("order").IsValid())

		parsed, err := domain.ParseStockTargetType("  MATERIAL ")
		require.NoError(t, err)
		assert.Equal(t, domain.StockTargetMaterial, parsed)

		parsed, err = domain.ParseStockTargetType("product_variant")
		require.NoError(t, err)
		assert.Equal(t, domain.StockTargetProductVariant, parsed)

		_, err = domain.ParseStockTargetType("produto")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "target_type")
	})

	t.Run("StockMovementType", func(t *testing.T) {
		allValid := []domain.StockMovementType{
			domain.MovementPurchaseIn,
			domain.MovementProductionOut,
			domain.MovementProductionIn,
			domain.MovementOrderOut,
			domain.MovementCancellationRefund,
			domain.MovementAdjustment,
			domain.MovementLoss,
		}
		for _, m := range allValid {
			assert.True(t, m.IsValid())
			parsed, err := domain.ParseStockMovementType(" " + string(m) + " ")
			require.NoError(t, err)
			assert.Equal(t, m, parsed)
		}

		assert.False(t, domain.StockMovementType("transferencia").IsValid())
		_, err := domain.ParseStockMovementType("transferencia")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "movement_type")
	})
}

func TestConvertMilliToBase(t *testing.T) {
	t.Run("converts all supported units accurately", func(t *testing.T) {
		tests := []struct {
			name         string
			inputUnit    domain.MaterialInputUnit
			expectedBase domain.MaterialBaseUnit
			qtyMilli     int64
			want         int64
		}{
			{name: "g to g", inputUnit: domain.InputUnitGram, expectedBase: domain.BaseUnitGram, qtyMilli: 250_000, want: 250_000},
			{name: "kg to g", inputUnit: domain.InputUnitKilogram, expectedBase: domain.BaseUnitGram, qtyMilli: 2_500, want: 2_500_000},
			{name: "ml to ml", inputUnit: domain.InputUnitML, expectedBase: domain.BaseUnitML, qtyMilli: 350_000, want: 350_000},
			{name: "l to ml", inputUnit: domain.InputUnitLiter, expectedBase: domain.BaseUnitML, qtyMilli: 1_500, want: 1_500_000},
			{name: "un to un", inputUnit: domain.InputUnitUnity, expectedBase: domain.BaseUnitUnity, qtyMilli: 12_000, want: 12_000},
			{name: "zero quantity", inputUnit: domain.InputUnitKilogram, expectedBase: domain.BaseUnitGram, qtyMilli: 0, want: 0},
			{name: "empty expectedBase allows any valid unit", inputUnit: domain.InputUnitLiter, expectedBase: "", qtyMilli: 3_000, want: 3_000_000},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got, err := domain.ConvertMilliToBase(tc.inputUnit, tc.expectedBase, tc.qtyMilli)
				require.NoError(t, err)
				assert.Equal(t, tc.want, got)
			})
		}
	})

	t.Run("rejects incompatible units, unknown unit, negative quantity and overflow", func(t *testing.T) {
		tests := []struct {
			name         string
			inputUnit    domain.MaterialInputUnit
			expectedBase domain.MaterialBaseUnit
			qtyMilli     int64
			detailKey    string
		}{
			{name: "kg into ml", inputUnit: domain.InputUnitKilogram, expectedBase: domain.BaseUnitML, qtyMilli: 1_000, detailKey: "unit"},
			{name: "l into g", inputUnit: domain.InputUnitLiter, expectedBase: domain.BaseUnitGram, qtyMilli: 1_000, detailKey: "unit"},
			{name: "un into g", inputUnit: domain.InputUnitUnity, expectedBase: domain.BaseUnitGram, qtyMilli: 1_000, detailKey: "unit"},
			{name: "g into un", inputUnit: domain.InputUnitGram, expectedBase: domain.BaseUnitUnity, qtyMilli: 1_000, detailKey: "unit"},
			{name: "unknown unit", inputUnit: domain.MaterialInputUnit("oz"), expectedBase: domain.BaseUnitGram, qtyMilli: 1_000, detailKey: "unit"},
			{name: "negative quantity", inputUnit: domain.InputUnitGram, expectedBase: domain.BaseUnitGram, qtyMilli: -1, detailKey: "quantity"},
			{name: "overflow kg to g", inputUnit: domain.InputUnitKilogram, expectedBase: domain.BaseUnitGram, qtyMilli: (math.MaxInt64 / 1000) + 1, detailKey: "quantity"},
			{name: "overflow l to ml", inputUnit: domain.InputUnitLiter, expectedBase: domain.BaseUnitML, qtyMilli: math.MaxInt64, detailKey: "quantity"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, err := domain.ConvertMilliToBase(tc.inputUnit, tc.expectedBase, tc.qtyMilli)
				require.Error(t, err)
				domErr, ok := domain.AsDomainError(err)
				require.True(t, ok)
				assert.Equal(t, domain.CodeValidation, domErr.Code)
				assert.Contains(t, domErr.Details, tc.detailKey)
			})
		}
	})
}

func TestMaterialHelpers(t *testing.T) {
	mat := domain.Material{
		CurrentStockMilli:  5_000,
		ReservedStockMilli: 2_000,
		MinStockMilli:      3_000,
		AvgCostMicroCents:  500_000, // 0.5 centavo/g
	}
	assert.Equal(t, int64(3_000), mat.AvailableStockMilli())
	assert.True(t, mat.IsLowStock()) // 3000 <= 3000
	assert.Equal(t, int64(1), mat.AvgUnitCostCents())

	mat.MinStockMilli = 2_999
	assert.False(t, mat.IsLowStock())

	overReserved := domain.Material{
		CurrentStockMilli:  1_000,
		ReservedStockMilli: 2_500,
		MinStockMilli:      0,
	}
	assert.Equal(t, int64(0), overReserved.AvailableStockMilli())
	assert.True(t, overReserved.IsLowStock())
}

func TestMicroCentsToCentsRoundHalfUp(t *testing.T) {
	assert.Equal(t, int64(0), domain.MicroCentsToCentsRoundHalfUp(-100))
	assert.Equal(t, int64(0), domain.MicroCentsToCentsRoundHalfUp(0))
	assert.Equal(t, int64(0), domain.MicroCentsToCentsRoundHalfUp(499_999))
	assert.Equal(t, int64(1), domain.MicroCentsToCentsRoundHalfUp(500_000))
	assert.Equal(t, int64(1), domain.MicroCentsToCentsRoundHalfUp(999_999))
	assert.Equal(t, int64(2), domain.MicroCentsToCentsRoundHalfUp(1_500_000))
	assert.Equal(t, int64(500), domain.MicroCentsToCentsRoundHalfUp(500_000_000))
}

func TestCalculateWeightedAvgCostMicroCents(t *testing.T) {
	t.Run("cheap material precision: sugar R$ 5,00/kg yields 500_000 micro-cents/g", func(t *testing.T) {
		// 1 kg = 1.000g = 1.000.000 milli-g; R$ 5,00 = 500 centavos -> 0.5 centavo/g = 500_000 micro-centavos/g.
		avg, err := domain.CalculateWeightedAvgCostMicroCents(0, 0, 1_000_000, 500)
		require.NoError(t, err)
		assert.Equal(t, int64(500_000), avg)
		// Não zera para 0 centavos/g ao converter custo de 100g de receita!
		cost100gMicros := domain.CalculateMaterialQuantityCostMicroCents(100_000, avg)
		assert.Equal(t, int64(50_000_000), cost100gMicros)
		assert.Equal(t, int64(50), domain.MicroCentsToCentsRoundHalfUp(cost100gMicros))
	})

	t.Run("weighted blend of two different purchases", func(t *testing.T) {
		// Compra 1: 1 kg a R$ 5,00 -> 500_000 micro-cents/g.
		avg1, err := domain.CalculateWeightedAvgCostMicroCents(0, 0, 1_000_000, 500)
		require.NoError(t, err)
		assert.Equal(t, int64(500_000), avg1)

		// Compra 2: 2 kg a R$ 14,00 -> total 3 kg por R$ 19,00 = 633_333.333... -> 633_333 micro-cents/g.
		avg2, err := domain.CalculateWeightedAvgCostMicroCents(1_000_000, avg1, 2_000_000, 1400)
		require.NoError(t, err)
		assert.Equal(t, int64(633_333), avg2)
	})

	t.Run("zero-cost bonus purchase dilutes average cost", func(t *testing.T) {
		// 1 kg a 600_000 micro-cents/g + 1 kg bonificado (custo 0) -> 300_000 micro-cents/g.
		avg, err := domain.CalculateWeightedAvgCostMicroCents(1_000_000, 600_000, 1_000_000, 0)
		require.NoError(t, err)
		assert.Equal(t, int64(300_000), avg)
	})

	t.Run("negative existing stock or avg cost are clamped to zero", func(t *testing.T) {
		avg, err := domain.CalculateWeightedAvgCostMicroCents(-500, -100, 1_000_000, 500)
		require.NoError(t, err)
		assert.Equal(t, int64(500_000), avg)
	})

	t.Run("rejects non-positive added stock, negative total cost and int64 overflow", func(t *testing.T) {
		_, err := domain.CalculateWeightedAvgCostMicroCents(0, 0, 0, 100)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		_, err = domain.CalculateWeightedAvgCostMicroCents(0, 0, -10, 100)
		require.Error(t, err)

		_, err = domain.CalculateWeightedAvgCostMicroCents(0, 0, 100, -1)
		require.Error(t, err)

		// Overflow: 1 milli com custo muito alto * 10^9 excede MaxInt64
		_, err = domain.CalculateWeightedAvgCostMicroCents(0, 0, 1, math.MaxInt64)
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})
}

func TestCalculateMaterialQuantityCostMicroCents(t *testing.T) {
	assert.Equal(t, int64(0), domain.CalculateMaterialQuantityCostMicroCents(0, 500_000))
	assert.Equal(t, int64(0), domain.CalculateMaterialQuantityCostMicroCents(-100, 500_000))
	assert.Equal(t, int64(0), domain.CalculateMaterialQuantityCostMicroCents(100_000, 0))
	assert.Equal(t, int64(0), domain.CalculateMaterialQuantityCostMicroCents(100_000, -5))

	// 150g (150_000 milli) a 500_000 micro-cents/g = 75_000_000 micro-cents = 75 cents
	cost := domain.CalculateMaterialQuantityCostMicroCents(150_000, 500_000)
	assert.Equal(t, int64(75_000_000), cost)
	assert.Equal(t, int64(75), domain.MicroCentsToCentsRoundHalfUp(cost))

	// Half-up rounding in micro-cents: (1 * 1500 + 500) / 1000 = 2
	assert.Equal(t, int64(2), domain.CalculateMaterialQuantityCostMicroCents(1, 1_500))

	// Overflow clamps to MaxInt64
	assert.Equal(t, int64(math.MaxInt64), domain.CalculateMaterialQuantityCostMicroCents(math.MaxInt64, math.MaxInt64))
}

func TestCalculateBatchMaterialConsumptionMilli(t *testing.T) {
	t.Run("exact division", func(t *testing.T) {
		req, err := domain.CalculateBatchMaterialConsumptionMilli(300_000, 6, 3)
		require.NoError(t, err)
		assert.Equal(t, int64(600_000), req)
	})

	t.Run("ceiling rounding when yield does not divide evenly", func(t *testing.T) {
		// 100g (100_000 milli) para rendimento de 3 unidades; produzindo 1 -> ceil(100_000 / 3) = 33_334 milli
		req, err := domain.CalculateBatchMaterialConsumptionMilli(100_000, 1, 3)
		require.NoError(t, err)
		assert.Equal(t, int64(33_334), req)

		// Produzindo 2 de rendimento 3 -> ceil(200_000 / 3) = 66_667 milli
		req2, err := domain.CalculateBatchMaterialConsumptionMilli(100_000, 2, 3)
		require.NoError(t, err)
		assert.Equal(t, int64(66_667), req2)
	})

	t.Run("rejects invalid parameters and overflow", func(t *testing.T) {
		for _, tc := range []struct {
			qty, prod, yield int64
		}{
			{0, 1, 1},
			{-10, 1, 1},
			{100, 0, 1},
			{100, -2, 1},
			{100, 1, 0},
			{100, 1, -3},
		} {
			_, err := domain.CalculateBatchMaterialConsumptionMilli(tc.qty, int(tc.prod), int(tc.yield))
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeValidation, domErr.Code)
		}

		// Overflow: MaxInt64 * 2 / 1 > MaxInt64
		_, err := domain.CalculateBatchMaterialConsumptionMilli(math.MaxInt64, 2, 1)
		require.Error(t, err)
	})
}

func TestCalculateRecipeCosts(t *testing.T) {
	items := []domain.RecipeItem{
		{
			ID:                uuid.New(),
			MaterialID:        uuid.New(),
			MaterialName:      "Açúcar",
			BaseUnit:          domain.BaseUnitGram,
			QuantityMilli:     200_000, // 200g * 500_000 micro-cents/g = 100 centavos
			AvgCostMicroCents: 500_000,
		},
		{
			ID:                uuid.New(),
			MaterialID:        uuid.New(),
			MaterialName:      "Chocolate",
			BaseUnit:          domain.BaseUnitGram,
			QuantityMilli:     100_000, // 100g * 9_000_000 micro-cents/g = 900 centavos
			AvgCostMicroCents: 9_000_000,
		},
	}

	t.Run("sums items, computes unit cost, positive margin and suggested price", func(t *testing.T) {
		target50Pct := int64(5000) // 50%
		itemCosts, batchCost, unitCost, marginCents, marginBps, suggested, err := domain.CalculateRecipeCosts(
			items, 5, 1000, &target50Pct,
		)
		require.NoError(t, err)
		assert.Equal(t, []int64{100, 900}, itemCosts)
		assert.Equal(t, int64(1000), batchCost)
		assert.Equal(t, int64(200), unitCost)
		assert.Equal(t, int64(800), marginCents)
		assert.Equal(t, int64(8000), marginBps)
		require.NotNil(t, suggested)
		// unitCost 200 / (1 - 0.50) = 400
		assert.Equal(t, int64(400), *suggested)
	})

	t.Run("negative margin rounds half-up signed", func(t *testing.T) {
		// batchCost = 1000, yield = 2 -> unitCost = 500; price = 300 -> margin = -200, bps = -200*10000/300 = -6667
		_, batchCost, unitCost, marginCents, marginBps, suggested, err := domain.CalculateRecipeCosts(
			items, 2, 300, nil,
		)
		require.NoError(t, err)
		assert.Equal(t, int64(1000), batchCost)
		assert.Equal(t, int64(500), unitCost)
		assert.Equal(t, int64(-200), marginCents)
		assert.Equal(t, int64(-6667), marginBps)
		assert.Nil(t, suggested)
	})

	t.Run("zero variant price yields zero margin bps", func(t *testing.T) {
		_, _, unitCost, marginCents, marginBps, _, err := domain.CalculateRecipeCosts(
			items, 4, 0, nil,
		)
		require.NoError(t, err)
		assert.Equal(t, int64(250), unitCost)
		assert.Equal(t, int64(-250), marginCents)
		assert.Equal(t, int64(0), marginBps)
	})

	t.Run("target_margin_bps boundary values 0 and 9999 valid, <0 and >=10000 invalid", func(t *testing.T) {
		bps0 := int64(0)
		_, _, unitCost, _, _, suggested0, err := domain.CalculateRecipeCosts(items, 5, 1000, &bps0)
		require.NoError(t, err)
		require.NotNil(t, suggested0)
		assert.Equal(t, unitCost, *suggested0)

		bps9999 := int64(9999)
		_, _, _, _, _, suggested9999, err := domain.CalculateRecipeCosts(items, 5, 1000, &bps9999)
		require.NoError(t, err)
		require.NotNil(t, suggested9999)
		assert.Equal(t, int64(200)*10000, *suggested9999)

		for _, invalidBps := range []int64{-1, 10000, 15000} {
			v := invalidBps
			_, _, _, _, _, _, err := domain.CalculateRecipeCosts(items, 5, 1000, &v)
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeValidation, domErr.Code)
			assert.Contains(t, domErr.Details, "target_margin_bps")
		}
	})

	t.Run("rejects non-positive yield_units", func(t *testing.T) {
		_, _, _, _, _, _, err := domain.CalculateRecipeCosts(items, 0, 1000, nil)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})
}
