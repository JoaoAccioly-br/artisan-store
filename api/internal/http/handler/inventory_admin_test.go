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

type stubInventoryUseCase struct {
	listSuppliersFn         func(ctx context.Context, active *bool, search *string, page, pageSize int) ([]domain.Supplier, domain.PaginationMeta, error)
	createSupplierFn        func(ctx context.Context, input service.CreateSupplierInput) (*domain.Supplier, error)
	getSupplierFn           func(ctx context.Context, id uuid.UUID) (*domain.Supplier, error)
	updateSupplierFn        func(ctx context.Context, id uuid.UUID, input service.UpdateSupplierInput) (*domain.Supplier, error)
	deleteSupplierFn        func(ctx context.Context, id uuid.UUID) error
	listMaterialsFn         func(ctx context.Context, filter service.MaterialListFilter, page, pageSize int) ([]domain.Material, domain.PaginationMeta, error)
	createMaterialFn        func(ctx context.Context, actorID uuid.UUID, input service.CreateMaterialInput) (*domain.Material, error)
	getMaterialFn           func(ctx context.Context, id uuid.UUID) (*domain.Material, error)
	updateMaterialFn        func(ctx context.Context, id uuid.UUID, input service.UpdateMaterialInput) (*domain.Material, error)
	deleteMaterialFn        func(ctx context.Context, id uuid.UUID) error
	listRecipesFn           func(ctx context.Context, targetMarginBps *int64, page, pageSize int) ([]domain.Recipe, domain.PaginationMeta, error)
	getRecipeFn             func(ctx context.Context, variantID uuid.UUID, targetMarginBps *int64) (*domain.Recipe, error)
	upsertRecipeFn          func(ctx context.Context, variantID uuid.UUID, input service.UpsertRecipeInput) (*domain.Recipe, error)
	deleteRecipeFn          func(ctx context.Context, variantID uuid.UUID) error
	listProductionBatchesFn func(ctx context.Context, variantID *uuid.UUID, page, pageSize int) ([]domain.ProductionBatch, domain.PaginationMeta, error)
	getProductionBatchFn    func(ctx context.Context, id uuid.UUID) (*domain.ProductionBatch, error)
	createProductionBatchFn func(ctx context.Context, actorID uuid.UUID, input service.CreateProductionBatchInput) (*domain.ProductionBatch, error)
	listStockMovementsFn    func(ctx context.Context, filter service.StockMovementFilter, page, pageSize int) ([]domain.StockMovement, domain.PaginationMeta, error)
	createStockMovementFn   func(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, input service.CreateStockMovementInput) (*domain.StockMovement, []domain.StockAlert, error)
	listStockAlertsFn       func(ctx context.Context) ([]domain.StockAlert, []domain.StockAlert, error)
}

func (s *stubInventoryUseCase) ListSuppliers(ctx context.Context, active *bool, search *string, page, pageSize int) ([]domain.Supplier, domain.PaginationMeta, error) {
	if s.listSuppliersFn != nil {
		return s.listSuppliersFn(ctx, active, search, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubInventoryUseCase) CreateSupplier(ctx context.Context, input service.CreateSupplierInput) (*domain.Supplier, error) {
	if s.createSupplierFn != nil {
		return s.createSupplierFn(ctx, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) GetSupplier(ctx context.Context, id uuid.UUID) (*domain.Supplier, error) {
	if s.getSupplierFn != nil {
		return s.getSupplierFn(ctx, id)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) UpdateSupplier(ctx context.Context, id uuid.UUID, input service.UpdateSupplierInput) (*domain.Supplier, error) {
	if s.updateSupplierFn != nil {
		return s.updateSupplierFn(ctx, id, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) DeleteSupplier(ctx context.Context, id uuid.UUID) error {
	if s.deleteSupplierFn != nil {
		return s.deleteSupplierFn(ctx, id)
	}
	return nil
}

func (s *stubInventoryUseCase) ListMaterials(ctx context.Context, filter service.MaterialListFilter, page, pageSize int) ([]domain.Material, domain.PaginationMeta, error) {
	if s.listMaterialsFn != nil {
		return s.listMaterialsFn(ctx, filter, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubInventoryUseCase) CreateMaterial(ctx context.Context, actorID uuid.UUID, input service.CreateMaterialInput) (*domain.Material, error) {
	if s.createMaterialFn != nil {
		return s.createMaterialFn(ctx, actorID, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) GetMaterial(ctx context.Context, id uuid.UUID) (*domain.Material, error) {
	if s.getMaterialFn != nil {
		return s.getMaterialFn(ctx, id)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) UpdateMaterial(ctx context.Context, id uuid.UUID, input service.UpdateMaterialInput) (*domain.Material, error) {
	if s.updateMaterialFn != nil {
		return s.updateMaterialFn(ctx, id, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) DeleteMaterial(ctx context.Context, id uuid.UUID) error {
	if s.deleteMaterialFn != nil {
		return s.deleteMaterialFn(ctx, id)
	}
	return nil
}

func (s *stubInventoryUseCase) ListRecipes(ctx context.Context, targetMarginBps *int64, page, pageSize int) ([]domain.Recipe, domain.PaginationMeta, error) {
	if s.listRecipesFn != nil {
		return s.listRecipesFn(ctx, targetMarginBps, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubInventoryUseCase) GetRecipe(ctx context.Context, variantID uuid.UUID, targetMarginBps *int64) (*domain.Recipe, error) {
	if s.getRecipeFn != nil {
		return s.getRecipeFn(ctx, variantID, targetMarginBps)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) UpsertRecipe(ctx context.Context, variantID uuid.UUID, input service.UpsertRecipeInput) (*domain.Recipe, error) {
	if s.upsertRecipeFn != nil {
		return s.upsertRecipeFn(ctx, variantID, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) DeleteRecipe(ctx context.Context, variantID uuid.UUID) error {
	if s.deleteRecipeFn != nil {
		return s.deleteRecipeFn(ctx, variantID)
	}
	return nil
}

func (s *stubInventoryUseCase) ListProductionBatches(ctx context.Context, variantID *uuid.UUID, page, pageSize int) ([]domain.ProductionBatch, domain.PaginationMeta, error) {
	if s.listProductionBatchesFn != nil {
		return s.listProductionBatchesFn(ctx, variantID, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubInventoryUseCase) GetProductionBatch(ctx context.Context, id uuid.UUID) (*domain.ProductionBatch, error) {
	if s.getProductionBatchFn != nil {
		return s.getProductionBatchFn(ctx, id)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) CreateProductionBatch(ctx context.Context, actorID uuid.UUID, input service.CreateProductionBatchInput) (*domain.ProductionBatch, error) {
	if s.createProductionBatchFn != nil {
		return s.createProductionBatchFn(ctx, actorID, input)
	}
	return nil, nil
}

func (s *stubInventoryUseCase) ListStockMovements(ctx context.Context, filter service.StockMovementFilter, page, pageSize int) ([]domain.StockMovement, domain.PaginationMeta, error) {
	if s.listStockMovementsFn != nil {
		return s.listStockMovementsFn(ctx, filter, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubInventoryUseCase) CreateStockMovement(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, input service.CreateStockMovementInput) (*domain.StockMovement, []domain.StockAlert, error) {
	if s.createStockMovementFn != nil {
		return s.createStockMovementFn(ctx, actorID, actorRole, input)
	}
	return nil, nil, nil
}

func (s *stubInventoryUseCase) ListStockAlerts(ctx context.Context) ([]domain.StockAlert, []domain.StockAlert, error) {
	if s.listStockAlertsFn != nil {
		return s.listStockAlertsFn(ctx)
	}
	return nil, nil, nil
}

func TestServer_InventoryHandlers_GuardClauses(t *testing.T) {
	ctx := context.Background()
	actorID, err := uuid.NewV7()
	require.NoError(t, err)
	authCtx := middleware.ContextWithAuthenticatedUser(ctx, middleware.AuthenticatedUser{
		ID:    actorID,
		Email: "admin@doceria.com",
		Role:  domain.RoleAdmin,
	})

	t.Run("nil inventory service returns 500 internal error across all 19 endpoints", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{})

		_, err := srv.AdminListSuppliers(authCtx, oapi.AdminListSuppliersRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminCreateSupplier(authCtx, oapi.AdminCreateSupplierRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminGetSupplier(authCtx, oapi.AdminGetSupplierRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminUpdateSupplier(authCtx, oapi.AdminUpdateSupplierRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminDeleteSupplier(authCtx, oapi.AdminDeleteSupplierRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)

		_, err = srv.AdminListMaterials(authCtx, oapi.AdminListMaterialsRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminCreateMaterial(authCtx, oapi.AdminCreateMaterialRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminGetMaterial(authCtx, oapi.AdminGetMaterialRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminUpdateMaterial(authCtx, oapi.AdminUpdateMaterialRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminDeleteMaterial(authCtx, oapi.AdminDeleteMaterialRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)

		_, err = srv.AdminListRecipes(authCtx, oapi.AdminListRecipesRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminGetRecipe(authCtx, oapi.AdminGetRecipeRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminUpsertRecipe(authCtx, oapi.AdminUpsertRecipeRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminDeleteRecipe(authCtx, oapi.AdminDeleteRecipeRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)

		_, err = srv.AdminListProductionBatches(authCtx, oapi.AdminListProductionBatchesRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminCreateProductionBatch(authCtx, oapi.AdminCreateProductionBatchRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminGetProductionBatch(authCtx, oapi.AdminGetProductionBatchRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)

		_, err = srv.AdminListStockMovements(authCtx, oapi.AdminListStockMovementsRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminCreateStockMovement(authCtx, oapi.AdminCreateStockMovementRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
		_, err = srv.AdminListStockAlerts(authCtx, oapi.AdminListStockAlertsRequestObject{})
		assertDomainCode(t, err, domain.CodeInternal)
	})

	t.Run("nil request bodies return 400 validation error", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{Inventory: &stubInventoryUseCase{}})

		_, err := srv.AdminCreateSupplier(authCtx, oapi.AdminCreateSupplierRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminUpdateSupplier(authCtx, oapi.AdminUpdateSupplierRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminCreateMaterial(authCtx, oapi.AdminCreateMaterialRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminUpdateMaterial(authCtx, oapi.AdminUpdateMaterialRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminUpsertRecipe(authCtx, oapi.AdminUpsertRecipeRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminCreateProductionBatch(authCtx, oapi.AdminCreateProductionBatchRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
		_, err = srv.AdminCreateStockMovement(authCtx, oapi.AdminCreateStockMovementRequestObject{Body: nil})
		assertDomainCode(t, err, domain.CodeValidation)
	})

	t.Run("missing authenticated user in context returns 401 unauthorized", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{Inventory: &stubInventoryUseCase{}})

		_, err := srv.AdminCreateMaterial(ctx, oapi.AdminCreateMaterialRequestObject{
			Body: &oapi.AdminCreateMaterialJSONRequestBody{
				Name: "Chocolate",
				Unit: oapi.MaterialInputUnitKg,
			},
		})
		assertDomainCode(t, err, domain.CodeUnauthorized)

		_, err = srv.AdminCreateProductionBatch(ctx, oapi.AdminCreateProductionBatchRequestObject{
			Body: &oapi.AdminCreateProductionBatchJSONRequestBody{
				ProductVariantId: openapi_types.UUID(uuid.New()),
				QuantityProduced: 5,
			},
		})
		assertDomainCode(t, err, domain.CodeUnauthorized)

		_, err = srv.AdminCreateStockMovement(ctx, oapi.AdminCreateStockMovementRequestObject{
			Body: &oapi.AdminCreateStockMovementJSONRequestBody{
				TargetType:   oapi.Material,
				TargetId:     openapi_types.UUID(uuid.New()),
				MovementType: oapi.ManualStockMovementTypePerda,
				Quantity:     1000,
			},
		})
		assertDomainCode(t, err, domain.CodeUnauthorized)
	})

	t.Run("invalid target_type or movement_type returns 400 validation error", func(t *testing.T) {
		srv := handler.NewServer(handler.ServerDeps{Inventory: &stubInventoryUseCase{}})

		badTarget := oapi.StockTargetType("order")
		_, err := srv.AdminListStockMovements(authCtx, oapi.AdminListStockMovementsRequestObject{
			Params: oapi.AdminListStockMovementsParams{TargetType: &badTarget},
		})
		assertDomainCode(t, err, domain.CodeValidation)

		badMov := oapi.StockMovementType("transferencia")
		_, err = srv.AdminListStockMovements(authCtx, oapi.AdminListStockMovementsRequestObject{
			Params: oapi.AdminListStockMovementsParams{MovementType: &badMov},
		})
		assertDomainCode(t, err, domain.CodeValidation)

		_, err = srv.AdminCreateStockMovement(authCtx, oapi.AdminCreateStockMovementRequestObject{
			Body: &oapi.AdminCreateStockMovementJSONRequestBody{
				TargetType:   badTarget,
				TargetId:     openapi_types.UUID(uuid.New()),
				MovementType: oapi.ManualStockMovementTypePerda,
				Quantity:     10,
			},
		})
		assertDomainCode(t, err, domain.CodeValidation)

		_, err = srv.AdminCreateStockMovement(authCtx, oapi.AdminCreateStockMovementRequestObject{
			Body: &oapi.AdminCreateStockMovementJSONRequestBody{
				TargetType:   oapi.Material,
				TargetId:     openapi_types.UUID(uuid.New()),
				MovementType: oapi.ManualStockMovementType("transferencia"),
				Quantity:     10,
			},
		})
		assertDomainCode(t, err, domain.CodeValidation)
	})
}

func TestServer_InventoryHandlers_MappingAndDelegation(t *testing.T) {
	actorID := uuid.New()
	authCtx := middleware.ContextWithAuthenticatedUser(context.Background(), middleware.AuthenticatedUser{
		ID:    actorID,
		Email: "cozinha@doceria.com",
		Role:  domain.RoleCozinha,
	})
	now := time.Now().UTC()
	supID := uuid.New()
	matID := uuid.New()
	varID := uuid.New()
	prodID := uuid.New()
	batchID := uuid.New()
	orderID := uuid.New()

	stub := &stubInventoryUseCase{
		createSupplierFn: func(_ context.Context, input service.CreateSupplierInput) (*domain.Supplier, error) {
			assert.True(t, input.Active)
			return &domain.Supplier{
				ID:        supID,
				Name:      input.Name,
				Active:    input.Active,
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
		createMaterialFn: func(_ context.Context, gotActor uuid.UUID, input service.CreateMaterialInput) (*domain.Material, error) {
			assert.Equal(t, actorID, gotActor)
			assert.Equal(t, &supID, input.SupplierID)
			assert.Equal(t, int64(500_000), input.MinStockMilli)
			return &domain.Material{
				ID:                 matID,
				SupplierID:         input.SupplierID,
				Name:               input.Name,
				BaseUnit:           domain.BaseUnitGram,
				CurrentStockMilli:  1_000_000,
				ReservedStockMilli: 0,
				MinStockMilli:      500_000,
				AvgCostMicroCents:  500_000,
				Active:             true,
				CreatedAt:          now,
				UpdatedAt:          now,
			}, nil
		},
		getRecipeFn: func(_ context.Context, variantID uuid.UUID, targetMarginBps *int64) (*domain.Recipe, error) {
			assert.Equal(t, varID, variantID)
			require.NotNil(t, targetMarginBps)
			assert.Equal(t, int64(5000), *targetMarginBps)
			suggested := int64(400)
			return &domain.Recipe{
				ID:                  uuid.New(),
				ProductID:           prodID,
				ProductName:         "Brigadeiro",
				ProductVariantID:    varID,
				VariantName:         "Unidade",
				VariantPriceCents:   600,
				YieldUnits:          5,
				BatchCostCents:      1000,
				UnitCostCents:       200,
				SuggestedPriceCents: &suggested,
				Items: []domain.RecipeItem{
					{
						ID:                uuid.New(),
						MaterialID:        matID,
						MaterialName:      "Açúcar",
						BaseUnit:          domain.BaseUnitGram,
						QuantityMilli:     200_000,
						AvgCostMicroCents: 500_000,
						ItemCostCents:     100,
						SortOrder:         1,
					},
				},
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
		createStockMovementFn: func(_ context.Context, gotActor uuid.UUID, gotRole domain.Role, input service.CreateStockMovementInput) (*domain.StockMovement, []domain.StockAlert, error) {
			assert.Equal(t, actorID, gotActor)
			assert.Equal(t, domain.RoleCozinha, gotRole)
			assert.Equal(t, domain.MovementLoss, input.MovementType)
			unitCost := int64(1)
			totalCost := int64(50)
			return &domain.StockMovement{
				ID:                uuid.New(),
				TargetType:        domain.StockTargetMaterial,
				TargetID:          matID,
				MovementType:      domain.MovementLoss,
				QuantityDelta:     -100_000,
				BalanceAfter:      400_000,
				UnitCostCents:     &unitCost,
				TotalCostCents:    &totalCost,
				Reason:            "Caiu no chão",
				OrderID:           &orderID,
				ProductionBatchID: &batchID,
				CreatedBy:         &gotActor,
				CreatedByName:     "Ana Cozinha",
				CreatedAt:         now,
			}, []domain.StockAlert{
				{
					TargetType: domain.StockTargetMaterial,
					TargetID:   matID,
					Name:       "Açúcar",
					Unit:       "g",
					Available:  400_000,
					MinStock:   500_000,
				},
			}, nil
		},
	}

	srv := handler.NewServer(handler.ServerDeps{Inventory: stub})

	supResp, err := srv.AdminCreateSupplier(authCtx, oapi.AdminCreateSupplierRequestObject{
		Body: &oapi.AdminCreateSupplierJSONRequestBody{Name: "Cacau Sul"},
	})
	require.NoError(t, err)
	createdSup, ok := supResp.(oapi.AdminCreateSupplier201JSONResponse)
	require.True(t, ok)
	assert.Equal(t, "Cacau Sul", createdSup.Name)
	assert.True(t, createdSup.Active)

	oapiSupID := openapi_types.UUID(supID)
	minStock := int64(500_000)
	matResp, err := srv.AdminCreateMaterial(authCtx, oapi.AdminCreateMaterialRequestObject{
		Body: &oapi.AdminCreateMaterialJSONRequestBody{
			SupplierId:    &oapiSupID,
			Name:          "Açúcar",
			Unit:          oapi.MaterialInputUnitKg,
			MinStockMilli: &minStock,
		},
	})
	require.NoError(t, err)
	createdMat, ok := matResp.(oapi.AdminCreateMaterial201JSONResponse)
	require.True(t, ok)
	assert.Equal(t, int64(500_000), createdMat.AvgUnitCostMicroCents)
	assert.Equal(t, int64(1), createdMat.AvgUnitCostCents)
	assert.False(t, createdMat.LowStock)

	bps := 5000
	recResp, err := srv.AdminGetRecipe(authCtx, oapi.AdminGetRecipeRequestObject{
		VariantId: openapi_types.UUID(varID),
		Params:    oapi.AdminGetRecipeParams{TargetMarginBps: &bps},
	})
	require.NoError(t, err)
	gotRec, ok := recResp.(oapi.AdminGetRecipe200JSONResponse)
	require.True(t, ok)
	require.NotNil(t, gotRec.SuggestedPriceCents)
	assert.Equal(t, int64(400), *gotRec.SuggestedPriceCents)
	require.Len(t, gotRec.Items, 1)

	reason := "Caiu no chão"
	movResp, err := srv.AdminCreateStockMovement(authCtx, oapi.AdminCreateStockMovementRequestObject{
		Body: &oapi.AdminCreateStockMovementJSONRequestBody{
			TargetType:   oapi.Material,
			TargetId:     openapi_types.UUID(matID),
			MovementType: oapi.ManualStockMovementTypePerda,
			Quantity:     100_000,
			Reason:       &reason,
		},
	})
	require.NoError(t, err)
	createdMov, ok := movResp.(oapi.AdminCreateStockMovement201JSONResponse)
	require.True(t, ok)
	assert.Equal(t, int64(-100_000), createdMov.Movement.QuantityDelta)
	require.NotNil(t, createdMov.Movement.OrderId)
	require.NotNil(t, createdMov.Movement.ProductionBatchId)
	require.Len(t, createdMov.LowStockAlerts, 1)
}
