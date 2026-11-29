package handler

import (
	"context"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// AdminListSuppliers lista fornecedores paginados com filtros opcionais.
func (s *Server) AdminListSuppliers(ctx context.Context, request oapi.AdminListSuppliersRequestObject) (oapi.AdminListSuppliersResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	suppliers, meta, err := s.inventory.ListSuppliers(ctx, request.Params.Active, request.Params.Search, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.SupplierResponse, 0, len(suppliers))
	for _, sup := range suppliers {
		items = append(items, toOAPISupplier(sup))
	}

	return oapi.AdminListSuppliers200JSONResponse{
		Data: items,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateSupplier cadastra um novo fornecedor.
func (s *Server) AdminCreateSupplier(ctx context.Context, request oapi.AdminCreateSupplierRequestObject) (oapi.AdminCreateSupplierResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	active := true
	if request.Body.Active != nil {
		active = *request.Body.Active
	}

	sup, err := s.inventory.CreateSupplier(ctx, service.CreateSupplierInput{
		Name:        request.Body.Name,
		ContactName: derefString(request.Body.ContactName),
		Phone:       derefString(request.Body.Phone),
		Email:       derefString(request.Body.Email),
		Notes:       derefString(request.Body.Notes),
		Active:      active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateSupplier201JSONResponse(toOAPISupplier(*sup)), nil
}

// AdminGetSupplier busca detalhes de um fornecedor por ID.
func (s *Server) AdminGetSupplier(ctx context.Context, request oapi.AdminGetSupplierRequestObject) (oapi.AdminGetSupplierResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	sup, err := s.inventory.GetSupplier(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetSupplier200JSONResponse(toOAPISupplier(*sup)), nil
}

// AdminUpdateSupplier atualiza dados de um fornecedor.
func (s *Server) AdminUpdateSupplier(ctx context.Context, request oapi.AdminUpdateSupplierRequestObject) (oapi.AdminUpdateSupplierResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	sup, err := s.inventory.UpdateSupplier(ctx, uuid.UUID(request.Id), service.UpdateSupplierInput{
		Name:        request.Body.Name,
		ContactName: request.Body.ContactName,
		Phone:       request.Body.Phone,
		Email:       request.Body.Email,
		Notes:       request.Body.Notes,
		Active:      request.Body.Active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateSupplier200JSONResponse(toOAPISupplier(*sup)), nil
}

// AdminDeleteSupplier remove um fornecedor sem insumos vinculados.
func (s *Server) AdminDeleteSupplier(ctx context.Context, request oapi.AdminDeleteSupplierRequestObject) (oapi.AdminDeleteSupplierResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	if err := s.inventory.DeleteSupplier(ctx, uuid.UUID(request.Id)); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteSupplier204Response{}, nil
}

// AdminListMaterials lista insumos paginados com filtros opcionais.
func (s *Server) AdminListMaterials(ctx context.Context, request oapi.AdminListMaterialsRequestObject) (oapi.AdminListMaterialsResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)

	var supID *uuid.UUID
	if request.Params.SupplierId != nil {
		parsed := uuid.UUID(*request.Params.SupplierId)
		supID = &parsed
	}

	materials, meta, err := s.inventory.ListMaterials(ctx, service.MaterialListFilter{
		Active:       request.Params.Active,
		SupplierID:   supID,
		LowStockOnly: request.Params.LowStockOnly,
		Search:       request.Params.Search,
	}, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.MaterialResponse, 0, len(materials))
	for _, m := range materials {
		items = append(items, toOAPIMaterial(m))
	}

	return oapi.AdminListMaterials200JSONResponse{
		Data: items,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateMaterial cadastra um novo insumo convertendo a unidade informada para a unidade base em milésimos.
func (s *Server) AdminCreateMaterial(ctx context.Context, request oapi.AdminCreateMaterialRequestObject) (oapi.AdminCreateMaterialResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}
	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não identificado no contexto")
	}

	var supID *uuid.UUID
	if request.Body.SupplierId != nil {
		parsed := uuid.UUID(*request.Body.SupplierId)
		supID = &parsed
	}

	minStock := int64(0)
	if request.Body.MinStockMilli != nil {
		minStock = *request.Body.MinStockMilli
	}
	initialStock := int64(0)
	if request.Body.InitialStockMilli != nil {
		initialStock = *request.Body.InitialStockMilli
	}
	initialCost := int64(0)
	if request.Body.InitialTotalCostCents != nil {
		initialCost = *request.Body.InitialTotalCostCents
	}
	active := true
	if request.Body.Active != nil {
		active = *request.Body.Active
	}

	mat, err := s.inventory.CreateMaterial(ctx, actor.ID, service.CreateMaterialInput{
		SupplierID:            supID,
		Name:                  request.Body.Name,
		Unit:                  domain.MaterialInputUnit(request.Body.Unit),
		MinStockMilli:         minStock,
		InitialStockMilli:     initialStock,
		InitialTotalCostCents: initialCost,
		Active:                active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateMaterial201JSONResponse(toOAPIMaterial(*mat)), nil
}

// AdminGetMaterial busca detalhes de um material por ID.
func (s *Server) AdminGetMaterial(ctx context.Context, request oapi.AdminGetMaterialRequestObject) (oapi.AdminGetMaterialResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	mat, err := s.inventory.GetMaterial(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetMaterial200JSONResponse(toOAPIMaterial(*mat)), nil
}

// AdminUpdateMaterial atualiza dados cadastrais e estoque mínimo de um material.
func (s *Server) AdminUpdateMaterial(ctx context.Context, request oapi.AdminUpdateMaterialRequestObject) (oapi.AdminUpdateMaterialResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	var supID *uuid.UUID
	if request.Body.SupplierId != nil {
		parsed := uuid.UUID(*request.Body.SupplierId)
		supID = &parsed
	}
	clearSupplier := false
	if request.Body.ClearSupplier != nil {
		clearSupplier = *request.Body.ClearSupplier
	}

	var inputUnit *domain.MaterialInputUnit
	if request.Body.Unit != nil {
		u := domain.MaterialInputUnit(*request.Body.Unit)
		inputUnit = &u
	}

	mat, err := s.inventory.UpdateMaterial(ctx, uuid.UUID(request.Id), service.UpdateMaterialInput{
		SupplierID:    supID,
		ClearSupplier: clearSupplier,
		Name:          request.Body.Name,
		MinStockMilli: request.Body.MinStockMilli,
		Unit:          inputUnit,
		Active:        request.Body.Active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateMaterial200JSONResponse(toOAPIMaterial(*mat)), nil
}

// AdminDeleteMaterial remove um material sem fichas técnicas ou histórico de estoque.
func (s *Server) AdminDeleteMaterial(ctx context.Context, request oapi.AdminDeleteMaterialRequestObject) (oapi.AdminDeleteMaterialResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	if err := s.inventory.DeleteMaterial(ctx, uuid.UUID(request.Id)); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteMaterial204Response{}, nil
}

// AdminListRecipes lista fichas técnicas paginadas com custo e margem calculados.
func (s *Server) AdminListRecipes(ctx context.Context, request oapi.AdminListRecipesRequestObject) (oapi.AdminListRecipesResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	var targetMarginBps *int64
	if request.Params.TargetMarginBps != nil {
		v := int64(*request.Params.TargetMarginBps)
		targetMarginBps = &v
	}

	recipes, meta, err := s.inventory.ListRecipes(ctx, targetMarginBps, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.RecipeResponse, 0, len(recipes))
	for _, r := range recipes {
		items = append(items, toOAPIRecipe(r))
	}

	return oapi.AdminListRecipes200JSONResponse{
		Data: items,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminGetRecipe retorna a ficha técnica de uma variação com cálculo de custo unitário e preço sugerido.
func (s *Server) AdminGetRecipe(ctx context.Context, request oapi.AdminGetRecipeRequestObject) (oapi.AdminGetRecipeResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	var targetMarginBps *int64
	if request.Params.TargetMarginBps != nil {
		v := int64(*request.Params.TargetMarginBps)
		targetMarginBps = &v
	}

	rec, err := s.inventory.GetRecipe(ctx, uuid.UUID(request.VariantId), targetMarginBps)
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetRecipe200JSONResponse(toOAPIRecipe(*rec)), nil
}

// AdminUpsertRecipe cria ou substitui completamente a ficha técnica de uma variação.
func (s *Server) AdminUpsertRecipe(ctx context.Context, request oapi.AdminUpsertRecipeRequestObject) (oapi.AdminUpsertRecipeResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	items := make([]service.RecipeItemInput, 0, len(request.Body.Items))
	for _, item := range request.Body.Items {
		var u *domain.MaterialInputUnit
		if item.Unit != nil {
			parsed := domain.MaterialInputUnit(*item.Unit)
			u = &parsed
		}
		items = append(items, service.RecipeItemInput{
			MaterialID:    uuid.UUID(item.MaterialId),
			QuantityMilli: item.QuantityMilli,
			Unit:          u,
			SortOrder:     item.SortOrder,
		})
	}

	rec, err := s.inventory.UpsertRecipe(ctx, uuid.UUID(request.VariantId), service.UpsertRecipeInput{
		YieldUnits: request.Body.YieldUnits,
		Notes:      derefString(request.Body.Notes),
		Items:      items,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpsertRecipe200JSONResponse(toOAPIRecipe(*rec)), nil
}

// AdminDeleteRecipe remove a ficha técnica vinculada a uma variação.
func (s *Server) AdminDeleteRecipe(ctx context.Context, request oapi.AdminDeleteRecipeRequestObject) (oapi.AdminDeleteRecipeResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	if err := s.inventory.DeleteRecipe(ctx, uuid.UUID(request.VariantId)); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteRecipe204Response{}, nil
}

// AdminListProductionBatches lista lotes de produção paginados.
func (s *Server) AdminListProductionBatches(ctx context.Context, request oapi.AdminListProductionBatchesRequestObject) (oapi.AdminListProductionBatchesResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	var variantID *uuid.UUID
	if request.Params.ProductVariantId != nil {
		parsed := uuid.UUID(*request.Params.ProductVariantId)
		variantID = &parsed
	}

	batches, meta, err := s.inventory.ListProductionBatches(ctx, variantID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.ProductionBatchResponse, 0, len(batches))
	for _, b := range batches {
		items = append(items, toOAPIProductionBatch(b))
	}

	return oapi.AdminListProductionBatches200JSONResponse{
		Data: items,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateProductionBatch registra um lote de produção transacional baixando insumos e incrementando a variação.
func (s *Server) AdminCreateProductionBatch(ctx context.Context, request oapi.AdminCreateProductionBatchRequestObject) (oapi.AdminCreateProductionBatchResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}
	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não identificado no contexto")
	}

	batch, err := s.inventory.CreateProductionBatch(ctx, actor.ID, service.CreateProductionBatchInput{
		ProductVariantID: uuid.UUID(request.Body.ProductVariantId),
		QuantityProduced: request.Body.QuantityProduced,
		Notes:            derefString(request.Body.Notes),
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateProductionBatch201JSONResponse(toOAPIProductionBatch(*batch)), nil
}

// AdminGetProductionBatch busca detalhes de um lote de produção por ID.
func (s *Server) AdminGetProductionBatch(ctx context.Context, request oapi.AdminGetProductionBatchRequestObject) (oapi.AdminGetProductionBatchResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	batch, err := s.inventory.GetProductionBatch(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetProductionBatch200JSONResponse(toOAPIProductionBatch(*batch)), nil
}

// AdminListStockMovements lista o histórico de movimentações de estoque com filtros opcionais.
func (s *Server) AdminListStockMovements(ctx context.Context, request oapi.AdminListStockMovementsRequestObject) (oapi.AdminListStockMovementsResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)

	var targetType *domain.StockTargetType
	if request.Params.TargetType != nil {
		parsed, err := domain.ParseStockTargetType(string(*request.Params.TargetType))
		if err != nil {
			return nil, err
		}
		targetType = &parsed
	}

	var targetID *uuid.UUID
	if request.Params.TargetId != nil {
		parsed := uuid.UUID(*request.Params.TargetId)
		targetID = &parsed
	}

	var movType *domain.StockMovementType
	if request.Params.MovementType != nil {
		parsed, err := domain.ParseStockMovementType(string(*request.Params.MovementType))
		if err != nil {
			return nil, err
		}
		movType = &parsed
	}

	movements, meta, err := s.inventory.ListStockMovements(ctx, service.StockMovementFilter{
		TargetType:   targetType,
		TargetID:     targetID,
		MovementType: movType,
	}, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.StockMovementResponse, 0, len(movements))
	for _, m := range movements {
		items = append(items, toOAPIStockMovement(m))
	}

	return oapi.AdminListStockMovements200JSONResponse{
		Data: items,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateStockMovement registra movimentação manual (entrada_compra, ajuste ou perda).
func (s *Server) AdminCreateStockMovement(ctx context.Context, request oapi.AdminCreateStockMovementRequestObject) (oapi.AdminCreateStockMovementResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}
	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não identificado no contexto")
	}

	targetType, err := domain.ParseStockTargetType(string(request.Body.TargetType))
	if err != nil {
		return nil, err
	}
	movType, err := domain.ParseStockMovementType(string(request.Body.MovementType))
	if err != nil {
		return nil, err
	}

	var adjDir *domain.AdjustmentDirection
	if request.Body.AdjustmentDirection != nil {
		dir := domain.AdjustmentDirection(*request.Body.AdjustmentDirection)
		adjDir = &dir
	}

	var unit *domain.MaterialInputUnit
	if request.Body.Unit != nil {
		u := domain.MaterialInputUnit(*request.Body.Unit)
		unit = &u
	}

	mov, alerts, err := s.inventory.CreateStockMovement(ctx, actor.ID, actor.Role, service.CreateStockMovementInput{
		TargetType:          targetType,
		TargetID:            uuid.UUID(request.Body.TargetId),
		MovementType:        movType,
		AdjustmentDirection: adjDir,
		Quantity:            request.Body.Quantity,
		Unit:                unit,
		TotalCostCents:      request.Body.TotalCostCents,
		Reason:              derefString(request.Body.Reason),
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateStockMovement201JSONResponse{
		Movement:       toOAPIStockMovement(*mov),
		LowStockAlerts: toOAPIStockAlerts(alerts),
	}, nil
}

// AdminListStockAlerts lista insumos e variações pronta-entrega ativos abaixo ou iguais ao mínimo.
func (s *Server) AdminListStockAlerts(ctx context.Context, _ oapi.AdminListStockAlertsRequestObject) (oapi.AdminListStockAlertsResponseObject, error) {
	if s.inventory == nil {
		return nil, domain.NewInternalError("Serviço de estoque não configurado", nil)
	}

	materials, variants, err := s.inventory.ListStockAlerts(ctx)
	if err != nil {
		return nil, err
	}

	return oapi.AdminListStockAlerts200JSONResponse{
		Materials: toOAPIStockAlerts(materials),
		Variants:  toOAPIStockAlerts(variants),
	}, nil
}

func resolvePaginationParams(pagePtr, pageSizePtr *int) (int, int) {
	page := 1
	if pagePtr != nil {
		page = *pagePtr
	}
	pageSize := 20
	if pageSizePtr != nil {
		pageSize = *pageSizePtr
	}
	return page, pageSize
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func toOAPISupplier(s domain.Supplier) oapi.SupplierResponse {
	return oapi.SupplierResponse{
		Id:          openapi_types.UUID(s.ID),
		Name:        s.Name,
		ContactName: s.ContactName,
		Phone:       s.Phone,
		Email:       s.Email,
		Notes:       s.Notes,
		Active:      s.Active,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func toOAPIMaterial(m domain.Material) oapi.MaterialResponse {
	var supID *openapi_types.UUID
	if m.SupplierID != nil {
		parsed := openapi_types.UUID(*m.SupplierID)
		supID = &parsed
	}
	return oapi.MaterialResponse{
		Id:                    openapi_types.UUID(m.ID),
		SupplierId:            supID,
		Name:                  m.Name,
		BaseUnit:              oapi.MaterialBaseUnit(m.BaseUnit),
		CurrentStockMilli:     m.CurrentStockMilli,
		ReservedStockMilli:    m.ReservedStockMilli,
		AvailableStockMilli:   m.AvailableStockMilli(),
		MinStockMilli:         m.MinStockMilli,
		AvgUnitCostCents:      m.AvgUnitCostCents(),
		AvgUnitCostMicroCents: m.AvgCostMicroCents,
		LowStock:              m.IsLowStock(),
		Active:                m.Active,
		CreatedAt:             m.CreatedAt,
		UpdatedAt:             m.UpdatedAt,
	}
}

func toOAPIRecipe(r domain.Recipe) oapi.RecipeResponse {
	items := make([]oapi.RecipeItemResponse, 0, len(r.Items))
	for _, it := range r.Items {
		items = append(items, oapi.RecipeItemResponse{
			Id:                    openapi_types.UUID(it.ID),
			MaterialId:            openapi_types.UUID(it.MaterialID),
			MaterialName:          it.MaterialName,
			BaseUnit:              oapi.MaterialBaseUnit(it.BaseUnit),
			QuantityMilli:         it.QuantityMilli,
			AvgUnitCostMicroCents: it.AvgCostMicroCents,
			ItemCostCents:         it.ItemCostCents,
			SortOrder:             it.SortOrder,
		})
	}
	return oapi.RecipeResponse{
		Id:                   openapi_types.UUID(r.ID),
		ProductId:            openapi_types.UUID(r.ProductID),
		ProductName:          r.ProductName,
		ProductVariantId:     openapi_types.UUID(r.ProductVariantID),
		VariantName:          r.VariantName,
		VariantPriceCents:    r.VariantPriceCents,
		YieldUnits:           r.YieldUnits,
		Notes:                r.Notes,
		BatchCostCents:       r.BatchCostCents,
		UnitCostCents:        r.UnitCostCents,
		EstimatedMarginCents: r.EstimatedMarginCents,
		EstimatedMarginBps:   r.EstimatedMarginBps,
		SuggestedPriceCents:  r.SuggestedPriceCents,
		Items:                items,
		CreatedAt:            r.CreatedAt,
		UpdatedAt:            r.UpdatedAt,
	}
}

func toOAPIProductionBatch(b domain.ProductionBatch) oapi.ProductionBatchResponse {
	return oapi.ProductionBatchResponse{
		Id:                     openapi_types.UUID(b.ID),
		ProductId:              openapi_types.UUID(b.ProductID),
		ProductName:            b.ProductName,
		ProductVariantId:       openapi_types.UUID(b.ProductVariantID),
		VariantName:            b.VariantName,
		QuantityProduced:       b.QuantityProduced,
		TotalMaterialCostCents: b.TotalMaterialCostCents,
		Notes:                  b.Notes,
		ProducedBy:             openapi_types.UUID(b.ProducedBy),
		ProducedByName:         b.ProducedByName,
		LowStockAlerts:         toOAPIStockAlerts(b.LowStockAlerts),
		CreatedAt:              b.CreatedAt,
	}
}

func toOAPIStockMovement(m domain.StockMovement) oapi.StockMovementResponse {
	var orderID *openapi_types.UUID
	if m.OrderID != nil {
		parsed := openapi_types.UUID(*m.OrderID)
		orderID = &parsed
	}
	var batchID *openapi_types.UUID
	if m.ProductionBatchID != nil {
		parsed := openapi_types.UUID(*m.ProductionBatchID)
		batchID = &parsed
	}
	var createdBy *openapi_types.UUID
	if m.CreatedBy != nil {
		parsed := openapi_types.UUID(*m.CreatedBy)
		createdBy = &parsed
	}
	return oapi.StockMovementResponse{
		Id:                openapi_types.UUID(m.ID),
		TargetType:        oapi.StockTargetType(m.TargetType),
		TargetId:          openapi_types.UUID(m.TargetID),
		MovementType:      oapi.StockMovementType(m.MovementType),
		QuantityDelta:     m.QuantityDelta,
		BalanceAfter:      m.BalanceAfter,
		UnitCostCents:     m.UnitCostCents,
		TotalCostCents:    m.TotalCostCents,
		Reason:            m.Reason,
		OrderId:           orderID,
		ProductionBatchId: batchID,
		CreatedBy:         createdBy,
		CreatedByName:     m.CreatedByName,
		CreatedAt:         m.CreatedAt,
	}
}

func toOAPIStockAlerts(alerts []domain.StockAlert) []oapi.StockAlertItem {
	result := make([]oapi.StockAlertItem, 0, len(alerts))
	for _, a := range alerts {
		result = append(result, oapi.StockAlertItem{
			TargetType: oapi.StockTargetType(a.TargetType),
			TargetId:   openapi_types.UUID(a.TargetID),
			Name:       a.Name,
			Unit:       a.Unit,
			Available:  a.Available,
			MinStock:   a.MinStock,
		})
	}
	return result
}
