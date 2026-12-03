package service_test

import (
	"context"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

func assertServiceDomainCode(t *testing.T, err error, code domain.ErrorCode) *domain.Error {
	t.Helper()
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok, "expected *domain.Error, got %T: %v", err, err)
	assert.Equal(t, code, domErr.Code)
	return domErr
}

func TestNewInventoryService_Validation(t *testing.T) {
	svc, err := service.NewInventoryService(nil, nil)
	assert.Nil(t, svc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires database pool")
}

func TestInventoryService_ValidationAndRBAC_Unit(t *testing.T) {
	// Service com pool dummy não é chamado quando validações/RBAC falham antes do acesso ao banco;
	// aqui testamos regras que retornam antes de tocar o pool.
	ctx := context.Background()
	svc := &service.InventoryService{}
	actorID := uuid.New()
	targetID := uuid.New()

	t.Run("CreateSupplier validation", func(t *testing.T) {
		_, err := svc.CreateSupplier(ctx, service.CreateSupplierInput{
			Name:  "A",
			Email: "invalido",
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "email")
	})

	t.Run("UpdateSupplier validation", func(t *testing.T) {
		_, err := svc.UpdateSupplier(ctx, targetID, service.UpdateSupplierInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		short := "X"
		badEmail := "sem-arroba"
		_, err = svc.UpdateSupplier(ctx, targetID, service.UpdateSupplierInput{
			Name:  &short,
			Email: &badEmail,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "email")
	})

	t.Run("CreateMaterial validation", func(t *testing.T) {
		_, err := svc.CreateMaterial(ctx, actorID, service.CreateMaterialInput{
			Name:                  "A",
			Unit:                  domain.MaterialInputUnit("oz"),
			MinStockMilli:         -1,
			InitialStockMilli:     -1,
			InitialTotalCostCents: -1,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "unit")
		assert.Contains(t, domErr.Details, "min_stock_milli")
		assert.Contains(t, domErr.Details, "initial_stock_milli")
		assert.Contains(t, domErr.Details, "initial_total_cost_cents")

		_, err = svc.CreateMaterial(ctx, actorID, service.CreateMaterialInput{
			Name:                  "Açúcar",
			Unit:                  domain.InputUnitKilogram,
			InitialStockMilli:     0,
			InitialTotalCostCents: 500,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "initial_total_cost_cents")
	})

	t.Run("UpdateMaterial validation", func(t *testing.T) {
		_, err := svc.UpdateMaterial(ctx, targetID, service.UpdateMaterialInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		short := "X"
		neg := int64(-5)
		badUnit := domain.MaterialInputUnit("oz")
		_, err = svc.UpdateMaterial(ctx, targetID, service.UpdateMaterialInput{
			Name:          &short,
			MinStockMilli: &neg,
			Unit:          &badUnit,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "min_stock_milli")
		assert.Contains(t, domErr.Details, "unit")
	})

	t.Run("Recipe validation", func(t *testing.T) {
		negBps := int64(-1)
		highBps := int64(10000)

		_, _, err := svc.ListRecipes(ctx, &negBps, 1, 20)
		assertServiceDomainCode(t, err, domain.CodeValidation)
		_, _, err = svc.ListRecipes(ctx, &highBps, 1, 20)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, err = svc.GetRecipe(ctx, targetID, &negBps)
		assertServiceDomainCode(t, err, domain.CodeValidation)
		_, err = svc.GetRecipe(ctx, targetID, &highBps)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		badUnit := domain.MaterialInputUnit("oz")
		matID := uuid.New()
		_, err = svc.UpsertRecipe(ctx, targetID, service.UpsertRecipeInput{
			YieldUnits: 0,
			Items:      nil,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "yield_units")
		assert.Contains(t, domErr.Details, "items")

		_, err = svc.UpsertRecipe(ctx, targetID, service.UpsertRecipeInput{
			YieldUnits: 5,
			Items: []service.RecipeItemInput{
				{MaterialID: matID, QuantityMilli: 0, Unit: &badUnit},
				{MaterialID: matID, QuantityMilli: 100},
			},
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "items[0].quantity_milli")
		assert.Contains(t, domErr.Details, "items[0].unit")
		assert.Contains(t, domErr.Details, "items[1].material_id")
	})

	t.Run("CreateProductionBatch and ListStockMovements validation", func(t *testing.T) {
		_, err := svc.CreateProductionBatch(ctx, actorID, service.CreateProductionBatchInput{
			ProductVariantID: targetID,
			QuantityProduced: 0,
		})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		badTarget := domain.StockTargetType("order")
		_, _, err = svc.ListStockMovements(ctx, service.StockMovementFilter{TargetType: &badTarget}, 1, 20)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		badMov := domain.StockMovementType("transferencia")
		_, _, err = svc.ListStockMovements(ctx, service.StockMovementFilter{MovementType: &badMov}, 1, 20)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, _, err = svc.ListStockMovements(ctx, service.StockMovementFilter{}, 1, 101)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, _, err = svc.ListSuppliers(ctx, nil, nil, 1, 101)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, _, err = svc.ListMaterials(ctx, service.MaterialListFilter{}, 1, 101)
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, _, err = svc.ListProductionBatches(ctx, nil, 1, 101)
		assertServiceDomainCode(t, err, domain.CodeValidation)
	})

	t.Run("CreateStockMovement RBAC and field validation", func(t *testing.T) {
		cost := int64(1000)
		dirIn := domain.AdjustmentDirectionIn

		// Cozinha NÃO pode registrar entrada_compra nem ajuste -> 403 FORBIDDEN.
		_, _, err := svc.CreateStockMovement(ctx, actorID, domain.RoleCozinha, service.CreateStockMovementInput{
			TargetType:     domain.StockTargetMaterial,
			TargetID:       targetID,
			MovementType:   domain.MovementPurchaseIn,
			Quantity:       1000,
			TotalCostCents: &cost,
		})
		assertServiceDomainCode(t, err, domain.CodeForbidden)

		_, _, err = svc.CreateStockMovement(ctx, actorID, domain.RoleCozinha, service.CreateStockMovementInput{
			TargetType:          domain.StockTargetMaterial,
			TargetID:            targetID,
			MovementType:        domain.MovementAdjustment,
			AdjustmentDirection: &dirIn,
			Quantity:            1000,
		})
		assertServiceDomainCode(t, err, domain.CodeForbidden)

		// Tipo de movimentação não manual (ex.: saida_producao) -> 400
		_, _, err = svc.CreateStockMovement(ctx, actorID, domain.RoleAdmin, service.CreateStockMovementInput{
			TargetType:   domain.StockTargetMaterial,
			TargetID:     targetID,
			MovementType: domain.MovementProductionOut,
			Quantity:     1000,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "movement_type")

		// entrada_compra em product_variant sem total_cost_cents -> 400
		_, _, err = svc.CreateStockMovement(ctx, actorID, domain.RoleAdmin, service.CreateStockMovementInput{
			TargetType:   domain.StockTargetProductVariant,
			TargetID:     targetID,
			MovementType: domain.MovementPurchaseIn,
			Quantity:     0,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "target_type")
		assert.Contains(t, domErr.Details, "total_cost_cents")
		assert.Contains(t, domErr.Details, "quantity")

		// entrada_compra com total_cost_cents negativo -> 400
		negCost := int64(-10)
		_, _, err = svc.CreateStockMovement(ctx, actorID, domain.RoleAdmin, service.CreateStockMovementInput{
			TargetType:     domain.StockTargetMaterial,
			TargetID:       targetID,
			MovementType:   domain.MovementPurchaseIn,
			Quantity:       1000,
			TotalCostCents: &negCost,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "total_cost_cents")

		// ajuste sem direction e com unit inválida -> 400
		badDir := domain.AdjustmentDirection("sideways")
		badUnit := domain.MaterialInputUnit("oz")
		_, _, err = svc.CreateStockMovement(ctx, actorID, domain.RoleAdmin, service.CreateStockMovementInput{
			TargetType:          domain.StockTargetMaterial,
			TargetID:            targetID,
			MovementType:        domain.MovementAdjustment,
			AdjustmentDirection: &badDir,
			Quantity:            1000,
			Unit:                &badUnit,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "adjustment_direction")
		assert.Contains(t, domErr.Details, "unit")
	})
}

func TestInventoryService_Integration_EdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	pool := setupServicePostgres(t, "doceria_inventory_service_test")
	invSvc, err := service.NewInventoryService(pool, nil)
	require.NoError(t, err)

	userSvc := service.NewUserService(pool, testFastHasher())
	admin, err := userSvc.Create(ctx, service.CreateUserInput{
		Name:     "Admin Teste",
		Email:    "admin-inv@doceria.com",
		Password: "StrongPassword#123",
		Role:     domain.RoleAdmin,
	})
	require.NoError(t, err)

	catSvc, err := service.NewCatalogService(pool, nil, 1024, nil)
	require.NoError(t, err)
	cat, err := catSvc.CreateCategory(ctx, service.CreateCategoryInput{Name: "Doces", Active: true})
	require.NoError(t, err)
	prod, err := catSvc.CreateProduct(ctx, service.CreateProductInput{
		CategoryID:      cat.ID,
		Name:            "Brigadeiro",
		ServiceType:     domain.ServiceTypeReadyStock,
		Active:          true,
		AvailableOnline: true,
		Variants: []service.CreateVariantInput{
			{Name: "Unidade", PriceCents: 600, CurrentStock: 5, MinStock: 2, Active: true},
		},
	})
	require.NoError(t, err)
	variantID := prod.Variants[0].ID

	// 1. Not found cases
	missingID := uuid.New()
	_, err = invSvc.GetSupplier(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	newName := "Novo"
	_, err = invSvc.UpdateSupplier(ctx, missingID, service.UpdateSupplierInput{Name: &newName})
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	err = invSvc.DeleteSupplier(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	_, err = invSvc.GetMaterial(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	_, err = invSvc.UpdateMaterial(ctx, missingID, service.UpdateMaterialInput{Name: &newName})
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	err = invSvc.DeleteMaterial(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	_, err = invSvc.GetRecipe(ctx, missingID, nil)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	err = invSvc.DeleteRecipe(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)
	_, err = invSvc.GetProductionBatch(ctx, missingID)
	assertServiceDomainCode(t, err, domain.CodeNotFound)

	// 2. CreateMaterial com saldo inicial sem custo cria ajuste e avg_cost = 0
	sup, err := invSvc.CreateSupplier(ctx, service.CreateSupplierInput{Name: "Fornecedor 100%_A", Active: true})
	require.NoError(t, err)

	mat, err := invSvc.CreateMaterial(ctx, admin.ID, service.CreateMaterialInput{
		SupplierID:            &sup.ID,
		Name:                  "Leite Condensado",
		Unit:                  domain.InputUnitGram,
		MinStockMilli:         200_000,
		InitialStockMilli:     1_000_000,
		InitialTotalCostCents: 0,
		Active:                true,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(0), mat.AvgCostMicroCents)

	// Verifica movimento inicial como ajuste com custo nil
	movTypeAdj := domain.MovementAdjustment
	tMat := domain.StockTargetMaterial
	movs, _, err := invSvc.ListStockMovements(ctx, service.StockMovementFilter{
		TargetType:   &tMat,
		TargetID:     &mat.ID,
		MovementType: &movTypeAdj,
	}, 1, 10)
	require.NoError(t, err)
	require.Len(t, movs, 1)
	assert.Nil(t, movs[0].UnitCostCents)
	assert.Nil(t, movs[0].TotalCostCents)

	// 3. ClearSupplier e erro ao informar supplier inexistente
	_, err = invSvc.UpdateMaterial(ctx, mat.ID, service.UpdateMaterialInput{SupplierID: &missingID})
	assertServiceDomainCode(t, err, domain.CodeNotFound)

	clearedMat, err := invSvc.UpdateMaterial(ctx, mat.ID, service.UpdateMaterialInput{ClearSupplier: true})
	require.NoError(t, err)
	assert.Nil(t, clearedMat.SupplierID)

	// 4. product_variant rejeita unidade != 'un' e overflow de int32
	gramUnit := domain.InputUnitGram
	_, _, err = invSvc.CreateStockMovement(ctx, admin.ID, domain.RoleAdmin, service.CreateStockMovementInput{
		TargetType:   domain.StockTargetProductVariant,
		TargetID:     variantID,
		MovementType: domain.MovementLoss,
		Quantity:     1,
		Unit:         &gramUnit,
	})
	domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
	assert.Contains(t, domErr.Details, "unit")

	_, _, err = invSvc.CreateStockMovement(ctx, admin.ID, domain.RoleAdmin, service.CreateStockMovementInput{
		TargetType:          domain.StockTargetProductVariant,
		TargetID:            variantID,
		MovementType:        domain.MovementAdjustment,
		AdjustmentDirection: ptrAdjustmentDir(domain.AdjustmentDirectionIn),
		Quantity:            int64(math.MaxInt32) + 1,
	})
	assertServiceDomainCode(t, err, domain.CodeValidation)

	// Saldo resultante > MaxInt32 (variant já tem 5)
	_, _, err = invSvc.CreateStockMovement(ctx, admin.ID, domain.RoleAdmin, service.CreateStockMovementInput{
		TargetType:          domain.StockTargetProductVariant,
		TargetID:            variantID,
		MovementType:        domain.MovementAdjustment,
		AdjustmentDirection: ptrAdjustmentDir(domain.AdjustmentDirectionIn),
		Quantity:            int64(math.MaxInt32),
	})
	assertServiceDomainCode(t, err, domain.CodeValidation)

	// 5. Compra bonificada (custo 0) em material com custo médio > 0 dilui o custo médio
	cost1000 := int64(1000) // 1000 cents por 1kg (1_000_000 mg) após 1kg a custo 0 -> 2kg por 1000 cents = 500_000 micro-cents/g
	movBuy, _, err := invSvc.CreateStockMovement(ctx, admin.ID, domain.RoleAdmin, service.CreateStockMovementInput{
		TargetType:     domain.StockTargetMaterial,
		TargetID:       mat.ID,
		MovementType:   domain.MovementPurchaseIn,
		Quantity:       1_000_000,
		TotalCostCents: &cost1000,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(2_000_000), movBuy.BalanceAfter)

	matAfterBuy, err := invSvc.GetMaterial(ctx, mat.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(500_000), matAfterBuy.AvgCostMicroCents)

	// Compra com custo 0 (2kg) dilui pela metade: 4kg -> 250_000 micro-cents/g
	zeroCost := int64(0)
	_, _, err = invSvc.CreateStockMovement(ctx, admin.ID, domain.RoleAdmin, service.CreateStockMovementInput{
		TargetType:     domain.StockTargetMaterial,
		TargetID:       mat.ID,
		MovementType:   domain.MovementPurchaseIn,
		Quantity:       2_000_000,
		TotalCostCents: &zeroCost,
	})
	require.NoError(t, err)
	matAfterBonus, err := invSvc.GetMaterial(ctx, mat.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), matAfterBonus.AvgCostMicroCents)

	// 6. CreateProductionBatch com overflow de estoque da variante -> 400
	_, err = invSvc.CreateProductionBatch(ctx, admin.ID, service.CreateProductionBatchInput{
		ProductVariantID: variantID,
		QuantityProduced: math.MaxInt32,
	})
	assertServiceDomainCode(t, err, domain.CodeValidation)

	// Garante que security package continua importável/sem unused
	_ = security.DefaultArgon2idParams()
}

func ptrAdjustmentDir(d domain.AdjustmentDirection) *domain.AdjustmentDirection {
	return &d
}
