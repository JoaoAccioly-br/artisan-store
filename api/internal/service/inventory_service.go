package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

// CreateSupplierInput agrupa os dados para cadastro de fornecedor.
type CreateSupplierInput struct {
	Name        string
	ContactName string
	Phone       string
	Email       string
	Notes       string
	Active      bool
}

// UpdateSupplierInput agrupa os campos editáveis de um fornecedor.
type UpdateSupplierInput struct {
	Name        *string
	ContactName *string
	Phone       *string
	Email       *string
	Notes       *string
	Active      *bool
}

// MaterialListFilter define filtros administrativos de busca de materiais.
type MaterialListFilter struct {
	Active       *bool
	SupplierID   *uuid.UUID
	LowStockOnly *bool
	Search       *string
}

// CreateMaterialInput agrupa os dados para criação de material (insumo).
type CreateMaterialInput struct {
	SupplierID            *uuid.UUID
	Name                  string
	Unit                  domain.MaterialInputUnit
	MinStockMilli         int64
	InitialStockMilli     int64
	InitialTotalCostCents int64
	Active                bool
}

// UpdateMaterialInput agrupa os campos editáveis de um material.
type UpdateMaterialInput struct {
	SupplierID    *uuid.UUID
	ClearSupplier bool
	Name          *string
	MinStockMilli *int64
	Unit          *domain.MaterialInputUnit
	Active        *bool
}

// RecipeItemInput define um insumo componente na ficha técnica de uma variação.
type RecipeItemInput struct {
	MaterialID    uuid.UUID
	QuantityMilli int64
	Unit          *domain.MaterialInputUnit
	SortOrder     *int
}

// UpsertRecipeInput define a ficha técnica completa de uma variação de produto.
type UpsertRecipeInput struct {
	YieldUnits int
	Notes      string
	Items      []RecipeItemInput
}

// CreateProductionBatchInput agrupa os dados para registro de lote de produção.
type CreateProductionBatchInput struct {
	ProductVariantID uuid.UUID
	QuantityProduced int
	Notes            string
}

// StockMovementFilter define filtros de consulta no histórico de movimentações.
type StockMovementFilter struct {
	TargetType   *domain.StockTargetType
	TargetID     *uuid.UUID
	MovementType *domain.StockMovementType
}

// CreateStockMovementInput agrupa os dados para movimentação manual de estoque.
type CreateStockMovementInput struct {
	TargetType          domain.StockTargetType
	TargetID            uuid.UUID
	MovementType        domain.StockMovementType
	AdjustmentDirection *domain.AdjustmentDirection
	Quantity            int64
	Unit                *domain.MaterialInputUnit
	TotalCostCents      *int64
	Reason              string
}

// InventoryService concentra as regras de negócio de fornecedores, insumos, receitas, produção e estoque.
type InventoryService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	log     *slog.Logger
}

// NewInventoryService cria uma nova instância de InventoryService validando suas dependências.
func NewInventoryService(pool *pgxpool.Pool, log *slog.Logger) (*InventoryService, error) {
	if pool == nil {
		return nil, errors.New("inventory service requires database pool")
	}
	if log == nil {
		log = slog.Default()
	}

	return &InventoryService{
		pool:    pool,
		queries: sqlc.New(pool),
		log:     log,
	}, nil
}

// ListSuppliers retorna fornecedores paginados com filtros opcionais.
func (s *InventoryService) ListSuppliers(ctx context.Context, active *bool, search *string, page, pageSize int) ([]domain.Supplier, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var searchParam pgtype.Text
	if search != nil && strings.TrimSpace(*search) != "" {
		searchParam = pgtype.Text{String: escapeLikePattern(strings.TrimSpace(*search)), Valid: true}
	}

	activeParam := toPGTypeBool(active)
	total, err := s.queries.CountSuppliersByFilter(ctx, sqlc.CountSuppliersByFilterParams{
		Active: activeParam,
		Search: searchParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar fornecedores", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListSuppliers(ctx, sqlc.ListSuppliersParams{
		Active: activeParam,
		Search: searchParam,
		Offset: offset,
		Limit:  int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar fornecedores", err)
	}

	suppliers := make([]domain.Supplier, 0, len(rows))
	for _, r := range rows {
		suppliers = append(suppliers, mapSQLCSupplier(r))
	}
	return suppliers, domain.NewPaginationMeta(page, pageSize, total), nil
}

// CreateSupplier cadastra um novo fornecedor de insumos.
func (s *InventoryService) CreateSupplier(ctx context.Context, input CreateSupplierInput) (*domain.Supplier, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	details := make(map[string]any)
	if utf8.RuneCountInString(name) < 2 {
		details["name"] = "deve ter pelo menos 2 caracteres"
	}
	if email != "" && !isValidOptionalEmail(email) {
		details["email"] = "formato de e-mail inválido"
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para criação de fornecedor", details)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar identificador do fornecedor", err)
	}

	row, err := s.queries.CreateSupplier(ctx, sqlc.CreateSupplierParams{
		ID:          id,
		Name:        name,
		ContactName: strings.TrimSpace(input.ContactName),
		Phone:       strings.TrimSpace(input.Phone),
		Email:       email,
		Notes:       strings.TrimSpace(input.Notes),
		Active:      input.Active,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao criar fornecedor", err)
	}

	supplier := mapSQLCSupplier(row)
	return &supplier, nil
}

// GetSupplier busca um fornecedor por ID.
func (s *InventoryService) GetSupplier(ctx context.Context, id uuid.UUID) (*domain.Supplier, error) {
	row, err := s.queries.GetSupplierByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Fornecedor não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar fornecedor", err)
	}
	supplier := mapSQLCSupplier(row)
	return &supplier, nil
}

// UpdateSupplier atualiza dados cadastrais de um fornecedor existente.
func (s *InventoryService) UpdateSupplier(ctx context.Context, id uuid.UUID, input UpdateSupplierInput) (*domain.Supplier, error) {
	if input.Name == nil &&
		input.ContactName == nil &&
		input.Phone == nil &&
		input.Email == nil &&
		input.Notes == nil &&
		input.Active == nil {
		return nil, domain.NewValidationError("Informe ao menos um campo para atualização", nil)
	}

	details := make(map[string]any)
	if input.Name != nil && utf8.RuneCountInString(strings.TrimSpace(*input.Name)) < 2 {
		details["name"] = "deve ter pelo menos 2 caracteres"
	}
	if input.Email != nil && strings.TrimSpace(*input.Email) != "" && !isValidOptionalEmail(*input.Email) {
		details["email"] = "formato de e-mail inválido"
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para atualização de fornecedor", details)
	}

	var supplier domain.Supplier
	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		cur, err := q.GetSupplierByIDForUpdate(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Fornecedor não encontrado")
			}
			return domain.NewInternalError("Erro ao buscar fornecedor", err)
		}

		name := cur.Name
		if input.Name != nil {
			name = strings.TrimSpace(*input.Name)
		}
		contactName := cur.ContactName
		if input.ContactName != nil {
			contactName = strings.TrimSpace(*input.ContactName)
		}
		phone := cur.Phone
		if input.Phone != nil {
			phone = strings.TrimSpace(*input.Phone)
		}
		email := cur.Email
		if input.Email != nil {
			email = strings.TrimSpace(*input.Email)
		}
		notes := cur.Notes
		if input.Notes != nil {
			notes = strings.TrimSpace(*input.Notes)
		}
		active := cur.Active
		if input.Active != nil {
			active = *input.Active
		}

		saved, err := q.UpdateSupplier(ctx, sqlc.UpdateSupplierParams{
			ID:          id,
			Name:        name,
			ContactName: contactName,
			Phone:       phone,
			Email:       email,
			Notes:       notes,
			Active:      active,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Fornecedor não encontrado")
			}
			return domain.NewInternalError("Erro ao atualizar fornecedor", err)
		}

		supplier = mapSQLCSupplier(saved)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}
	return &supplier, nil
}

// DeleteSupplier remove um fornecedor se não possuir insumos vinculados.
func (s *InventoryService) DeleteSupplier(ctx context.Context, id uuid.UUID) error {
	rows, err := s.queries.DeleteSupplier(ctx, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolationCode {
			return domain.NewConflictError("Fornecedor possui insumos vinculados e não pode ser removido")
		}
		return domain.NewInternalError("Erro ao remover fornecedor", err)
	}
	if rows == 0 {
		return domain.NewNotFoundError("Fornecedor não encontrado")
	}
	return nil
}

// ListMaterials lista insumos paginados com filtros e sinalização de estoque baixo.
func (s *InventoryService) ListMaterials(ctx context.Context, filter MaterialListFilter, page, pageSize int) ([]domain.Material, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var supParam pgtype.UUID
	if filter.SupplierID != nil {
		supParam = pgtype.UUID{Bytes: *filter.SupplierID, Valid: true}
	}

	var searchParam pgtype.Text
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		searchParam = pgtype.Text{String: escapeLikePattern(strings.TrimSpace(*filter.Search)), Valid: true}
	}

	activeParam := toPGTypeBool(filter.Active)
	lowStockParam := toPGTypeBool(filter.LowStockOnly)

	total, err := s.queries.CountMaterialsByFilter(ctx, sqlc.CountMaterialsByFilterParams{
		Active:       activeParam,
		SupplierID:   supParam,
		LowStockOnly: lowStockParam,
		Search:       searchParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar materiais", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListMaterials(ctx, sqlc.ListMaterialsParams{
		Active:       activeParam,
		SupplierID:   supParam,
		LowStockOnly: lowStockParam,
		Search:       searchParam,
		Offset:       offset,
		Limit:        int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar materiais", err)
	}

	materials := make([]domain.Material, 0, len(rows))
	for _, r := range rows {
		materials = append(materials, mapSQLCMaterial(r))
	}
	return materials, domain.NewPaginationMeta(page, pageSize, total), nil
}

// CreateMaterial cadastra um novo insumo convertendo a unidade informada para a unidade base em milésimos.
func (s *InventoryService) CreateMaterial(ctx context.Context, actorID uuid.UUID, input CreateMaterialInput) (*domain.Material, error) {
	name := strings.TrimSpace(input.Name)
	details := make(map[string]any)
	if utf8.RuneCountInString(name) < 2 {
		details["name"] = "deve ter pelo menos 2 caracteres"
	}
	if input.MinStockMilli < 0 {
		details["min_stock_milli"] = "não pode ser negativo"
	}
	if input.InitialStockMilli < 0 {
		details["initial_stock_milli"] = "não pode ser negativo"
	}
	if input.InitialTotalCostCents < 0 {
		details["initial_total_cost_cents"] = "não pode ser negativo"
	}
	if input.InitialTotalCostCents > 0 && input.InitialStockMilli == 0 {
		details["initial_total_cost_cents"] = "custo inicial exige saldo inicial maior que zero"
	}
	parsedUnit, unitErr := domain.ParseInputUnit(string(input.Unit))
	if unitErr != nil {
		details["unit"] = "deve ser g, kg, ml, l ou un"
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para criação de material", details)
	}

	baseUnit, _, _ := parsedUnit.ToBase()
	minStockBaseMilli, err := domain.ConvertMilliToBase(parsedUnit, baseUnit, input.MinStockMilli)
	if err != nil {
		return nil, err
	}
	initialStockBaseMilli, err := domain.ConvertMilliToBase(parsedUnit, baseUnit, input.InitialStockMilli)
	if err != nil {
		return nil, err
	}

	var initialAvgCostMicro int64
	if initialStockBaseMilli > 0 && input.InitialTotalCostCents > 0 {
		initialAvgCostMicro, err = domain.CalculateWeightedAvgCostMicroCents(0, 0, initialStockBaseMilli, input.InitialTotalCostCents)
		if err != nil {
			return nil, err
		}
	}

	var created domain.Material
	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var supUUID pgtype.UUID
		if input.SupplierID != nil {
			if _, supErr := q.GetSupplierByID(ctx, *input.SupplierID); supErr != nil {
				if errors.Is(supErr, pgx.ErrNoRows) {
					return domain.NewNotFoundError("Fornecedor não encontrado")
				}
				return domain.NewInternalError("Erro ao verificar fornecedor", supErr)
			}
			supUUID = pgtype.UUID{Bytes: *input.SupplierID, Valid: true}
		}

		matID, idErr := uuid.NewV7()
		if idErr != nil {
			return domain.NewInternalError("Erro ao gerar identificador do material", idErr)
		}

		row, createErr := q.CreateMaterial(ctx, sqlc.CreateMaterialParams{
			ID:                 matID,
			SupplierID:         supUUID,
			Name:               name,
			BaseUnit:           string(baseUnit),
			CurrentStockMilli:  initialStockBaseMilli,
			ReservedStockMilli: 0,
			MinStockMilli:      minStockBaseMilli,
			AvgCostMicroCents:  initialAvgCostMicro,
			Active:             input.Active,
		})
		if createErr != nil {
			return mapMaterialDBError(createErr)
		}

		if initialStockBaseMilli > 0 {
			movID, movIDErr := uuid.NewV7()
			if movIDErr != nil {
				return domain.NewInternalError("Erro ao gerar identificador da movimentação inicial", movIDErr)
			}
			movType := domain.MovementAdjustment
			var unitCostParam, totalCostParam pgtype.Int8
			if input.InitialTotalCostCents > 0 {
				movType = domain.MovementPurchaseIn
				totalCostParam = pgtype.Int8{Int64: input.InitialTotalCostCents, Valid: true}
				unitCostParam = pgtype.Int8{Int64: domain.MicroCentsToCentsRoundHalfUp(initialAvgCostMicro), Valid: true}
			}
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:                movID,
				TargetType:        string(domain.StockTargetMaterial),
				TargetID:          matID,
				MovementType:      string(movType),
				QuantityDelta:     initialStockBaseMilli,
				BalanceAfter:      initialStockBaseMilli,
				UnitCostCents:     unitCostParam,
				TotalCostCents:    totalCostParam,
				Reason:            "Saldo inicial no cadastro do material",
				OrderID:           pgtype.UUID{},
				ProductionBatchID: pgtype.UUID{},
				CreatedBy:         pgtype.UUID{Bytes: actorID, Valid: true},
			}); movErr != nil {
				return domain.NewInternalError("Erro ao registrar movimentação inicial do material", movErr)
			}
		}

		created = mapSQLCMaterial(row)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return &created, nil
}

// GetMaterial busca detalhes de um material por ID.
func (s *InventoryService) GetMaterial(ctx context.Context, id uuid.UUID) (*domain.Material, error) {
	row, err := s.queries.GetMaterialByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Material não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar material", err)
	}
	mat := mapSQLCMaterial(row)
	return &mat, nil
}

// UpdateMaterial altera dados cadastrais, fornecedor ou estoque mínimo de um material (mantendo a unidade base imutável).
func (s *InventoryService) UpdateMaterial(ctx context.Context, id uuid.UUID, input UpdateMaterialInput) (*domain.Material, error) {
	if input.SupplierID == nil &&
		!input.ClearSupplier &&
		input.Name == nil &&
		input.MinStockMilli == nil &&
		input.Active == nil {
		return nil, domain.NewValidationError("Informe ao menos um campo para atualização", nil)
	}

	details := make(map[string]any)
	if input.ClearSupplier && input.SupplierID != nil {
		details["clear_supplier"] = "não pode ser enviado junto com supplier_id"
	}
	if input.Name != nil && utf8.RuneCountInString(strings.TrimSpace(*input.Name)) < 2 {
		details["name"] = "deve ter pelo menos 2 caracteres"
	}
	if input.MinStockMilli != nil && *input.MinStockMilli < 0 {
		details["min_stock_milli"] = "não pode ser negativo"
	}
	var parsedUnit *domain.MaterialInputUnit
	if input.Unit != nil {
		u, uErr := domain.ParseInputUnit(string(*input.Unit))
		if uErr != nil {
			details["unit"] = "deve ser g, kg, ml, l ou un"
		} else {
			parsedUnit = &u
		}
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para atualização de material", details)
	}

	var updated domain.Material
	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		cur, curErr := q.GetMaterialByIDForUpdate(ctx, id)
		if curErr != nil {
			if errors.Is(curErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Material não encontrado")
			}
			return domain.NewInternalError("Erro ao buscar material", curErr)
		}

		supUUID := cur.SupplierID
		if input.ClearSupplier {
			supUUID = pgtype.UUID{Valid: false}
		} else if input.SupplierID != nil {
			if _, supErr := q.GetSupplierByID(ctx, *input.SupplierID); supErr != nil {
				if errors.Is(supErr, pgx.ErrNoRows) {
					return domain.NewNotFoundError("Fornecedor não encontrado")
				}
				return domain.NewInternalError("Erro ao verificar fornecedor", supErr)
			}
			supUUID = pgtype.UUID{Bytes: *input.SupplierID, Valid: true}
		}

		name := cur.Name
		if input.Name != nil {
			name = strings.TrimSpace(*input.Name)
		}

		if parsedUnit != nil && input.MinStockMilli == nil {
			if _, convErr := domain.ConvertMilliToBase(*parsedUnit, domain.MaterialBaseUnit(cur.BaseUnit), 0); convErr != nil {
				return convErr
			}
		}

		minStock := cur.MinStockMilli
		if input.MinStockMilli != nil {
			unitToUse := domain.MaterialInputUnit(cur.BaseUnit)
			if parsedUnit != nil {
				unitToUse = *parsedUnit
			}
			convertedMin, convErr := domain.ConvertMilliToBase(unitToUse, domain.MaterialBaseUnit(cur.BaseUnit), *input.MinStockMilli)
			if convErr != nil {
				return convErr
			}
			minStock = convertedMin
		}

		active := cur.Active
		if input.Active != nil {
			active = *input.Active
		}

		saved, saveErr := q.UpdateMaterial(ctx, sqlc.UpdateMaterialParams{
			ID:            id,
			SupplierID:    supUUID,
			Name:          name,
			MinStockMilli: minStock,
			Active:        active,
		})
		if saveErr != nil {
			return mapMaterialDBError(saveErr)
		}
		updated = mapSQLCMaterial(saved)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}
	return &updated, nil
}

// DeleteMaterial remove um material somente se não possuir fichas técnicas ou histórico de movimentações.
func (s *InventoryService) DeleteMaterial(ctx context.Context, id uuid.UUID) error {
	return repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if _, err := q.GetMaterialByIDForDelete(ctx, id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Material não encontrado")
			}
			return domain.NewInternalError("Erro ao buscar material", err)
		}

		recipeCount, err := q.CountRecipeItemsByMaterial(ctx, id)
		if err != nil {
			return domain.NewInternalError("Erro ao verificar uso em receitas", err)
		}
		if recipeCount > 0 {
			return domain.NewConflictError("Material está vinculado a uma ou mais fichas técnicas e não pode ser removido")
		}

		movCount, err := q.CountStockMovementsByTarget(ctx, sqlc.CountStockMovementsByTargetParams{
			TargetType: string(domain.StockTargetMaterial),
			TargetID:   id,
		})
		if err != nil {
			return domain.NewInternalError("Erro ao verificar histórico de movimentações", err)
		}
		if movCount > 0 {
			return domain.NewConflictError("Material possui histórico de movimentações de estoque e não pode ser removido")
		}

		rows, delErr := q.DeleteMaterial(ctx, id)
		if delErr != nil {
			return domain.NewInternalError("Erro ao remover material", delErr)
		}
		if rows == 0 {
			return domain.NewNotFoundError("Material não encontrado")
		}
		return nil
	})
}

// ListRecipes lista fichas técnicas paginadas com custo calculado por lote e unidade e simulação opcional de margem.
func (s *InventoryService) ListRecipes(ctx context.Context, targetMarginBps *int64, page, pageSize int) ([]domain.Recipe, domain.PaginationMeta, error) {
	if targetMarginBps != nil && (*targetMarginBps < 0 || *targetMarginBps >= domain.BasisPointsScale) {
		return nil, domain.PaginationMeta{}, domain.NewValidationError("Margem alvo deve estar entre 0 e 9999 basis points", map[string]any{
			"target_margin_bps": "informe um valor entre 0 e 9999",
		})
	}

	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	total, err := s.queries.CountRecipes(ctx)
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar fichas técnicas", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListRecipes(ctx, sqlc.ListRecipesParams{
		Offset: offset,
		Limit:  int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar fichas técnicas", err)
	}

	recipeIDs := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		recipeIDs = append(recipeIDs, r.ID)
	}

	itemsByRecipe, err := s.loadRecipeItemsByRecipeIDs(ctx, s.queries, recipeIDs)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	recipes := make([]domain.Recipe, 0, len(rows))
	for _, r := range rows {
		rec, buildErr := buildDomainRecipe(
			r.ID, r.ProductID, r.ProductName, r.ProductVariantID, r.VariantName,
			r.VariantPriceCents, int(r.YieldUnits), r.Notes, r.CreatedAt, r.UpdatedAt,
			itemsByRecipe[r.ID], targetMarginBps,
		)
		if buildErr != nil {
			return nil, domain.PaginationMeta{}, buildErr
		}
		recipes = append(recipes, rec)
	}

	return recipes, domain.NewPaginationMeta(page, pageSize, total), nil
}

// GetRecipe busca a ficha técnica de uma variação com custos recalculados a partir do custo médio atual dos insumos.
func (s *InventoryService) GetRecipe(ctx context.Context, variantID uuid.UUID, targetMarginBps *int64) (*domain.Recipe, error) {
	if targetMarginBps != nil && (*targetMarginBps < 0 || *targetMarginBps >= domain.BasisPointsScale) {
		return nil, domain.NewValidationError("Margem alvo deve estar entre 0 e 9999 basis points", map[string]any{
			"target_margin_bps": "informe um valor entre 0 e 9999",
		})
	}

	row, err := s.queries.GetRecipeByVariantID(ctx, variantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Ficha técnica não encontrada para esta variação")
		}
		return nil, domain.NewInternalError("Erro ao buscar ficha técnica", err)
	}

	itemsMap, err := s.loadRecipeItemsByRecipeIDs(ctx, s.queries, []uuid.UUID{row.ID})
	if err != nil {
		return nil, err
	}

	rec, err := buildDomainRecipe(
		row.ID, row.ProductID, row.ProductName, row.ProductVariantID, row.VariantName,
		row.VariantPriceCents, int(row.YieldUnits), row.Notes, row.CreatedAt, row.UpdatedAt,
		itemsMap[row.ID], targetMarginBps,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// UpsertRecipe cria ou substitui atomicamente a ficha técnica de uma variação de produto.
func (s *InventoryService) UpsertRecipe(ctx context.Context, variantID uuid.UUID, input UpsertRecipeInput) (*domain.Recipe, error) {
	details := make(map[string]any)
	if input.YieldUnits <= 0 || input.YieldUnits > math.MaxInt32 {
		details["yield_units"] = "deve ser um inteiro positivo"
	}
	if len(input.Items) == 0 {
		details["items"] = "informe ao menos um insumo na ficha técnica"
	}

	seenMaterials := make(map[uuid.UUID]struct{}, len(input.Items))
	parsedUnits := make([]*domain.MaterialInputUnit, len(input.Items))
	matIDs := make([]uuid.UUID, 0, len(input.Items))

	for i, item := range input.Items {
		if item.QuantityMilli <= 0 {
			details[fmt.Sprintf("items[%d].quantity_milli", i)] = "deve ser maior que zero"
		}
		if _, dup := seenMaterials[item.MaterialID]; dup {
			details[fmt.Sprintf("items[%d].material_id", i)] = "material duplicado na receita"
		} else {
			seenMaterials[item.MaterialID] = struct{}{}
			matIDs = append(matIDs, item.MaterialID)
		}
		if item.Unit != nil {
			u, uErr := domain.ParseInputUnit(string(*item.Unit))
			if uErr != nil {
				details[fmt.Sprintf("items[%d].unit", i)] = "deve ser g, kg, ml, l ou un"
			} else {
				parsedUnits[i] = &u
			}
		}
		if item.SortOrder != nil {
			validateInt32Range(*item.SortOrder, fmt.Sprintf("items[%d].sort_order", i), details)
		}
	}
	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para ficha técnica", details)
	}

	sort.Slice(matIDs, func(i, j int) bool {
		return bytes.Compare(matIDs[i][:], matIDs[j][:]) < 0
	})

	var result domain.Recipe
	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if _, varErr := q.GetProductVariantWithProductByIDForUpdate(ctx, variantID); varErr != nil {
			if errors.Is(varErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Variante de produto não encontrada")
			}
			return domain.NewInternalError("Erro ao verificar variante de produto", varErr)
		}

		matRows, matsErr := q.ListMaterialsByIDsForKeyShare(ctx, matIDs)
		if matsErr != nil {
			return domain.NewInternalError("Erro ao buscar insumos da ficha técnica", matsErr)
		}
		matMap := make(map[uuid.UUID]sqlc.Material, len(matRows))
		for _, m := range matRows {
			matMap[m.ID] = m
		}

		type preparedRecipeItem struct {
			materialID    uuid.UUID
			quantityMilli int64
			sortOrder     int
		}
		prepared := make([]preparedRecipeItem, 0, len(input.Items))
		for i, item := range input.Items {
			mat, ok := matMap[item.MaterialID]
			if !ok {
				return domain.NewNotFoundError(fmt.Sprintf("Material %s não encontrado", item.MaterialID))
			}
			if !mat.Active {
				return domain.NewConflictError(fmt.Sprintf("Material %q está inativo e não pode ser usado em ficha técnica", mat.Name))
			}

			unitToUse := domain.MaterialInputUnit(mat.BaseUnit)
			if parsedUnits[i] != nil {
				unitToUse = *parsedUnits[i]
			}
			qtyBase, convErr := domain.ConvertMilliToBase(unitToUse, domain.MaterialBaseUnit(mat.BaseUnit), item.QuantityMilli)
			if convErr != nil {
				return convErr
			}
			if qtyBase <= 0 {
				return domain.NewValidationError("Quantidade convertida do ingrediente deve ser positiva", nil)
			}

			sortOrd := i
			if item.SortOrder != nil {
				sortOrd = *item.SortOrder
			}
			prepared = append(prepared, preparedRecipeItem{
				materialID:    item.MaterialID,
				quantityMilli: qtyBase,
				sortOrder:     sortOrd,
			})
		}

		// Insere em ordem determinística de MaterialID para alinhar locks implícitos de FK com CreateProductionBatch.
		sort.Slice(prepared, func(i, j int) bool {
			return bytes.Compare(prepared[i].materialID[:], prepared[j].materialID[:]) < 0
		})

		newRecipeID, idErr := uuid.NewV7()
		if idErr != nil {
			return domain.NewInternalError("Erro ao gerar identificador da receita", idErr)
		}

		upserted, upsertErr := q.UpsertRecipe(ctx, sqlc.UpsertRecipeParams{
			ID:               newRecipeID,
			ProductVariantID: variantID,
			YieldUnits:       int32(input.YieldUnits),
			Notes:            strings.TrimSpace(input.Notes),
		})
		if upsertErr != nil {
			return domain.NewInternalError("Erro ao salvar ficha técnica", upsertErr)
		}

		if delErr := q.DeleteRecipeItemsByRecipeID(ctx, upserted.ID); delErr != nil {
			return domain.NewInternalError("Erro ao limpar insumos anteriores da receita", delErr)
		}

		for _, item := range prepared {
			itemID, itemIDErr := uuid.NewV7()
			if itemIDErr != nil {
				return domain.NewInternalError("Erro ao gerar identificador do item da receita", itemIDErr)
			}
			if _, crErr := q.CreateRecipeItem(ctx, sqlc.CreateRecipeItemParams{
				ID:            itemID,
				RecipeID:      upserted.ID,
				MaterialID:    item.materialID,
				QuantityMilli: item.quantityMilli,
				SortOrder:     clampInt32(item.sortOrder),
			}); crErr != nil {
				var pgErr *pgconn.PgError
				if errors.As(crErr, &pgErr) && pgErr.Code == pgForeignKeyViolationCode {
					return domain.NewNotFoundError("Material não encontrado")
				}
				return domain.NewInternalError("Erro ao salvar item da ficha técnica", crErr)
			}
		}

		fullRow, getErr := q.GetRecipeByVariantID(ctx, variantID)
		if getErr != nil {
			return domain.NewInternalError("Erro ao recarregar ficha técnica salva", getErr)
		}
		itemsMap, loadErr := s.loadRecipeItemsByRecipeIDs(ctx, q, []uuid.UUID{fullRow.ID})
		if loadErr != nil {
			return loadErr
		}

		built, buildErr := buildDomainRecipe(
			fullRow.ID, fullRow.ProductID, fullRow.ProductName, fullRow.ProductVariantID, fullRow.VariantName,
			fullRow.VariantPriceCents, int(fullRow.YieldUnits), fullRow.Notes, fullRow.CreatedAt, fullRow.UpdatedAt,
			itemsMap[fullRow.ID], nil,
		)
		if buildErr != nil {
			return buildErr
		}
		result = built
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}
	return &result, nil
}

// DeleteRecipe remove a ficha técnica vinculada a uma variação.
func (s *InventoryService) DeleteRecipe(ctx context.Context, variantID uuid.UUID) error {
	rows, err := s.queries.DeleteRecipeByVariantID(ctx, variantID)
	if err != nil {
		return domain.NewInternalError("Erro ao remover ficha técnica", err)
	}
	if rows == 0 {
		return domain.NewNotFoundError("Ficha técnica não encontrada para esta variação")
	}
	return nil
}

// ListProductionBatches lista lotes de produção paginados com filtro opcional por variação.
func (s *InventoryService) ListProductionBatches(ctx context.Context, variantID *uuid.UUID, page, pageSize int) ([]domain.ProductionBatch, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var varParam pgtype.UUID
	if variantID != nil {
		varParam = pgtype.UUID{Bytes: *variantID, Valid: true}
	}

	total, err := s.queries.CountProductionBatchesByFilter(ctx, varParam)
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar lotes de produção", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListProductionBatches(ctx, sqlc.ListProductionBatchesParams{
		ProductVariantID: varParam,
		Offset:           offset,
		Limit:            int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar lotes de produção", err)
	}

	batches := make([]domain.ProductionBatch, 0, len(rows))
	for _, r := range rows {
		batches = append(batches, domain.ProductionBatch{
			ID:                     r.ID,
			ProductID:              r.ProductID,
			ProductName:            r.ProductName,
			ProductVariantID:       r.ProductVariantID,
			VariantName:            r.VariantName,
			QuantityProduced:       int(r.QuantityProduced),
			TotalMaterialCostCents: r.TotalMaterialCostCents,
			Notes:                  r.Notes,
			ProducedBy:             r.ProducedBy,
			ProducedByName:         r.ProducedByName,
			LowStockAlerts:         []domain.StockAlert{},
			CreatedAt:              r.CreatedAt.UTC(),
		})
	}
	return batches, domain.NewPaginationMeta(page, pageSize, total), nil
}

// GetProductionBatch busca detalhes de um lote de produção por ID.
func (s *InventoryService) GetProductionBatch(ctx context.Context, id uuid.UUID) (*domain.ProductionBatch, error) {
	r, err := s.queries.GetProductionBatchByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Lote de produção não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar lote de produção", err)
	}

	return &domain.ProductionBatch{
		ID:                     r.ID,
		ProductID:              r.ProductID,
		ProductName:            r.ProductName,
		ProductVariantID:       r.ProductVariantID,
		VariantName:            r.VariantName,
		QuantityProduced:       int(r.QuantityProduced),
		TotalMaterialCostCents: r.TotalMaterialCostCents,
		Notes:                  r.Notes,
		ProducedBy:             r.ProducedBy,
		ProducedByName:         r.ProducedByName,
		LowStockAlerts:         []domain.StockAlert{},
		CreatedAt:              r.CreatedAt.UTC(),
	}, nil
}

// CreateProductionBatch executa em transação atômica a baixa dos insumos da receita e o incremento do saldo da variação pronta-entrega.
func (s *InventoryService) CreateProductionBatch(ctx context.Context, actorID uuid.UUID, input CreateProductionBatchInput) (*domain.ProductionBatch, error) {
	if input.QuantityProduced <= 0 || input.QuantityProduced > math.MaxInt32 {
		return nil, domain.NewValidationError("Quantidade produzida deve ser um inteiro positivo", map[string]any{
			"quantity_produced": "informe um valor maior que zero",
		})
	}

	var result domain.ProductionBatch
	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		variantRow, varErr := q.GetProductVariantWithProductByIDForUpdate(ctx, input.ProductVariantID)
		if varErr != nil {
			if errors.Is(varErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Variante de produto não encontrada")
			}
			return domain.NewInternalError("Erro ao buscar variante de produto", varErr)
		}

		if !variantRow.Active || !variantRow.ProductActive {
			return domain.NewConflictError("Produto ou variação inativa não pode receber lote de produção")
		}
		if variantRow.ProductServiceType != string(domain.ServiceTypeReadyStock) {
			return domain.NewConflictError("Lotes de produção aplicam-se apenas a produtos de pronta_entrega")
		}

		if int64(variantRow.CurrentStock)+int64(input.QuantityProduced) > math.MaxInt32 {
			return domain.NewValidationError("Quantidade produzida excede a capacidade máxima de estoque da variação", nil)
		}

		recipeRow, recErr := q.GetRecipeByVariantIDForUpdate(ctx, input.ProductVariantID)
		if recErr != nil {
			if errors.Is(recErr, pgx.ErrNoRows) {
				return domain.NewConflictError("Variante não possui ficha técnica cadastrada")
			}
			return domain.NewInternalError("Erro ao buscar ficha técnica", recErr)
		}

		recipeItems, itemsErr := q.ListRecipeItemsByRecipeIDs(ctx, []uuid.UUID{recipeRow.ID})
		if itemsErr != nil {
			return domain.NewInternalError("Erro ao carregar insumos da ficha técnica", itemsErr)
		}
		if len(recipeItems) == 0 {
			return domain.NewConflictError("Ficha técnica não possui insumos cadastrados")
		}

		// Ordena os IDs de materiais para aquisição determinística de locks (previne deadlocks entre transações concorrentes).
		matIDs := make([]uuid.UUID, 0, len(recipeItems))
		seenIDs := make(map[uuid.UUID]struct{}, len(recipeItems))
		for _, item := range recipeItems {
			if _, seen := seenIDs[item.MaterialID]; !seen {
				seenIDs[item.MaterialID] = struct{}{}
				matIDs = append(matIDs, item.MaterialID)
			}
		}
		sort.Slice(matIDs, func(i, j int) bool {
			return bytes.Compare(matIDs[i][:], matIDs[j][:]) < 0
		})

		lockedMaterials, lockErr := q.ListMaterialsByIDsForUpdate(ctx, matIDs)
		if lockErr != nil {
			return domain.NewInternalError("Erro ao bloquear materiais da receita", lockErr)
		}
		matMap := make(map[uuid.UUID]domain.Material, len(lockedMaterials))
		for _, m := range lockedMaterials {
			matMap[m.ID] = mapSQLCMaterial(m)
		}

		type plannedDeduction struct {
			material      domain.Material
			requiredMilli int64
			itemCostMicro *big.Int
		}
		plan := make([]plannedDeduction, 0, len(recipeItems))
		shortages := make([]map[string]any, 0)
		totalCostMicro := big.NewInt(0)

		for _, item := range recipeItems {
			mat, ok := matMap[item.MaterialID]
			if !ok {
				return domain.NewConflictError("Insumo da receita não encontrado no estoque")
			}
			if !mat.Active {
				return domain.NewConflictError(fmt.Sprintf("Insumo %q está inativo e não pode ser consumido na produção", mat.Name))
			}
			reqMilli, calcErr := domain.CalculateBatchMaterialConsumptionMilli(
				item.QuantityMilli, input.QuantityProduced, int(recipeRow.YieldUnits),
			)
			if calcErr != nil {
				return calcErr
			}

			avail := mat.AvailableStockMilli()
			if avail < reqMilli {
				shortages = append(shortages, map[string]any{
					"material_id":     mat.ID.String(),
					"material_name":   mat.Name,
					"base_unit":       string(mat.BaseUnit),
					"required_milli":  reqMilli,
					"available_milli": avail,
				})
				continue
			}

			costMicro := domain.CalculateMaterialQuantityCostMicroCentsBig(reqMilli, mat.AvgCostMicroCents)
			totalCostMicro.Add(totalCostMicro, costMicro)
			plan = append(plan, plannedDeduction{
				material:      mat,
				requiredMilli: reqMilli,
				itemCostMicro: costMicro,
			})
		}

		if len(shortages) > 0 {
			return &domain.Error{
				Code:    domain.CodeConflict,
				Message: "Saldo disponível de insumos insuficiente para produzir o lote",
				Details: map[string]any{"shortages": shortages},
			}
		}

		totalMaterialCostCents, costErr := domain.MicroCentsToCentsRoundHalfUpBig(totalCostMicro)
		if costErr != nil {
			return costErr
		}
		varUnitCostCents, unitCostErr := domain.CalculateBatchUnitCostCentsBig(totalCostMicro, input.QuantityProduced)
		if unitCostErr != nil {
			return unitCostErr
		}
		batchID, batchIDErr := uuid.NewV7()
		if batchIDErr != nil {
			return domain.NewInternalError("Erro ao gerar identificador do lote de produção", batchIDErr)
		}

		if _, batchErr := q.CreateProductionBatch(ctx, sqlc.CreateProductionBatchParams{
			ID:                     batchID,
			ProductVariantID:       input.ProductVariantID,
			QuantityProduced:       int32(input.QuantityProduced),
			TotalMaterialCostCents: totalMaterialCostCents,
			Notes:                  strings.TrimSpace(input.Notes),
			ProducedBy:             actorID,
		}); batchErr != nil {
			return domain.NewInternalError("Erro ao registrar lote de produção", batchErr)
		}

		lowAlerts := make([]domain.StockAlert, 0)
		for _, p := range plan {
			newStock := p.material.CurrentStockMilli - p.requiredMilli
			updatedMatRow, updErr := q.UpdateMaterialStockAndCost(ctx, sqlc.UpdateMaterialStockAndCostParams{
				ID:                p.material.ID,
				CurrentStockMilli: newStock,
				AvgCostMicroCents: p.material.AvgCostMicroCents,
			})
			if updErr != nil {
				return domain.NewInternalError("Erro ao baixar estoque de material na produção", updErr)
			}
			updatedMat := mapSQLCMaterial(updatedMatRow)
			if updatedMat.Active && updatedMat.IsLowStock() {
				lowAlerts = append(lowAlerts, domain.StockAlert{
					TargetType: domain.StockTargetMaterial,
					TargetID:   updatedMat.ID,
					Name:       updatedMat.Name,
					Unit:       string(updatedMat.BaseUnit),
					Available:  updatedMat.AvailableStockMilli(),
					MinStock:   updatedMat.MinStockMilli,
				})
			}

			movID, movIDErr := uuid.NewV7()
			if movIDErr != nil {
				return domain.NewInternalError("Erro ao gerar identificador da movimentação de material", movIDErr)
			}
			itemCostCents, itemCostErr := domain.MicroCentsToCentsRoundHalfUpBig(p.itemCostMicro)
			if itemCostErr != nil {
				return itemCostErr
			}
			matAvgCents := p.material.AvgUnitCostCents()
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:                movID,
				TargetType:        string(domain.StockTargetMaterial),
				TargetID:          p.material.ID,
				MovementType:      string(domain.MovementProductionOut),
				QuantityDelta:     -p.requiredMilli,
				BalanceAfter:      newStock,
				UnitCostCents:     pgtype.Int8{Int64: matAvgCents, Valid: true},
				TotalCostCents:    pgtype.Int8{Int64: itemCostCents, Valid: true},
				Reason:            fmt.Sprintf("Consumo no lote de produção %s", batchID.String()),
				OrderID:           pgtype.UUID{},
				ProductionBatchID: pgtype.UUID{Bytes: batchID, Valid: true},
				CreatedBy:         pgtype.UUID{Bytes: actorID, Valid: true},
			}); movErr != nil {
				return domain.NewInternalError("Erro ao registrar saída de produção do material", movErr)
			}
		}

		newVariantStock := variantRow.CurrentStock + int32(input.QuantityProduced)
		if _, updVarErr := q.UpdateProductVariantCurrentStock(ctx, sqlc.UpdateProductVariantCurrentStockParams{
			ID:           input.ProductVariantID,
			CurrentStock: newVariantStock,
		}); updVarErr != nil {
			return domain.NewInternalError("Erro ao incrementar estoque da variação produzida", updVarErr)
		}

		prodMovID, prodMovIDErr := uuid.NewV7()
		if prodMovIDErr != nil {
			return domain.NewInternalError("Erro ao gerar identificador da entrada de produção", prodMovIDErr)
		}
		if _, prodMovErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
			ID:                prodMovID,
			TargetType:        string(domain.StockTargetProductVariant),
			TargetID:          input.ProductVariantID,
			MovementType:      string(domain.MovementProductionIn),
			QuantityDelta:     int64(input.QuantityProduced),
			BalanceAfter:      int64(newVariantStock),
			UnitCostCents:     pgtype.Int8{Int64: varUnitCostCents, Valid: true},
			TotalCostCents:    pgtype.Int8{Int64: totalMaterialCostCents, Valid: true},
			Reason:            fmt.Sprintf("Entrada do lote de produção %s", batchID.String()),
			OrderID:           pgtype.UUID{},
			ProductionBatchID: pgtype.UUID{Bytes: batchID, Valid: true},
			CreatedBy:         pgtype.UUID{Bytes: actorID, Valid: true},
		}); prodMovErr != nil {
			return domain.NewInternalError("Erro ao registrar movimentação da variação produzida", prodMovErr)
		}

		fullBatch, getErr := q.GetProductionBatchByID(ctx, batchID)
		if getErr != nil {
			return domain.NewInternalError("Erro ao carregar lote de produção criado", getErr)
		}

		result = domain.ProductionBatch{
			ID:                     fullBatch.ID,
			ProductID:              fullBatch.ProductID,
			ProductName:            fullBatch.ProductName,
			ProductVariantID:       fullBatch.ProductVariantID,
			VariantName:            fullBatch.VariantName,
			QuantityProduced:       int(fullBatch.QuantityProduced),
			TotalMaterialCostCents: fullBatch.TotalMaterialCostCents,
			Notes:                  fullBatch.Notes,
			ProducedBy:             fullBatch.ProducedBy,
			ProducedByName:         fullBatch.ProducedByName,
			LowStockAlerts:         lowAlerts,
			CreatedAt:              fullBatch.CreatedAt.UTC(),
		}
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	if len(result.LowStockAlerts) > 0 {
		s.log.Warn("low stock detected after production batch",
			slog.String("batch_id", result.ID.String()),
			slog.Int("alerts_count", len(result.LowStockAlerts)),
		)
	}

	return &result, nil
}

// ListStockMovements lista o razão de movimentações de estoque com filtros opcionais.
func (s *InventoryService) ListStockMovements(ctx context.Context, filter StockMovementFilter, page, pageSize int) ([]domain.StockMovement, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var targetTypeParam pgtype.Text
	if filter.TargetType != nil {
		if !filter.TargetType.IsValid() {
			return nil, domain.PaginationMeta{}, domain.NewValidationError("Tipo de alvo inválido", nil)
		}
		targetTypeParam = pgtype.Text{String: string(*filter.TargetType), Valid: true}
	}

	var targetIDParam pgtype.UUID
	if filter.TargetID != nil {
		targetIDParam = pgtype.UUID{Bytes: *filter.TargetID, Valid: true}
	}

	var movementTypeParam pgtype.Text
	if filter.MovementType != nil {
		if !filter.MovementType.IsValid() {
			return nil, domain.PaginationMeta{}, domain.NewValidationError("Tipo de movimentação inválido", nil)
		}
		movementTypeParam = pgtype.Text{String: string(*filter.MovementType), Valid: true}
	}

	total, err := s.queries.CountStockMovementsByFilter(ctx, sqlc.CountStockMovementsByFilterParams{
		TargetType:   targetTypeParam,
		TargetID:     targetIDParam,
		MovementType: movementTypeParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar movimentações de estoque", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListStockMovements(ctx, sqlc.ListStockMovementsParams{
		TargetType:   targetTypeParam,
		TargetID:     targetIDParam,
		MovementType: movementTypeParam,
		Offset:       offset,
		Limit:        int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar movimentações de estoque", err)
	}

	items := make([]domain.StockMovement, 0, len(rows))
	for _, r := range rows {
		items = append(items, mapSQLCStockMovement(r.ID, r.TargetType, r.TargetID, r.MovementType, r.QuantityDelta, r.BalanceAfter, r.UnitCostCents, r.TotalCostCents, r.Reason, r.OrderID, r.ProductionBatchID, r.CreatedBy, r.CreatedByName, r.CreatedAt))
	}
	return items, domain.NewPaginationMeta(page, pageSize, total), nil
}

// CreateStockMovement registra movimentação manual (entrada_compra, ajuste ou perda) respeitando RBAC e saldo disponível.
func (s *InventoryService) CreateStockMovement(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, input CreateStockMovementInput) (*domain.StockMovement, []domain.StockAlert, error) {
	allowed := actorRole == domain.RoleAdmin || (actorRole == domain.RoleCozinha && input.MovementType == domain.MovementLoss)
	if !allowed {
		return nil, nil, domain.NewForbiddenError("Permissão insuficiente para registrar esta movimentação de estoque")
	}

	details := make(map[string]any)
	if !input.TargetType.IsValid() {
		details["target_type"] = "deve ser material ou product_variant"
	}
	switch input.MovementType {
	case domain.MovementPurchaseIn, domain.MovementAdjustment, domain.MovementLoss:
	default:
		details["movement_type"] = "movimentação manual aceita apenas entrada_compra, ajuste ou perda"
	}
	if input.Quantity <= 0 {
		details["quantity"] = "deve ser maior que zero"
	}
	if input.MovementType == domain.MovementPurchaseIn {
		if input.TargetType != domain.StockTargetMaterial {
			details["target_type"] = "entrada_compra aplica-se apenas a material"
		}
		if input.TotalCostCents == nil {
			details["total_cost_cents"] = "custo total em centavos é obrigatório na entrada_compra"
		} else if *input.TotalCostCents < 0 {
			details["total_cost_cents"] = "não pode ser negativo"
		}
	}
	if input.MovementType == domain.MovementAdjustment {
		if input.AdjustmentDirection == nil || (*input.AdjustmentDirection != domain.AdjustmentDirectionIn && *input.AdjustmentDirection != domain.AdjustmentDirectionOut) {
			details["adjustment_direction"] = "informe 'in' ou 'out' para movimentação de ajuste"
		}
	}
	var parsedUnit *domain.MaterialInputUnit
	if input.Unit != nil {
		u, uErr := domain.ParseInputUnit(string(*input.Unit))
		if uErr != nil {
			details["unit"] = "deve ser g, kg, ml, l ou un"
		} else {
			parsedUnit = &u
		}
	}
	if len(details) > 0 {
		return nil, nil, domain.NewValidationError("Dados inválidos para movimentação de estoque", details)
	}

	var (
		created domain.StockMovement
		alerts  []domain.StockAlert
	)

	txErr := repository.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		switch input.TargetType {
		case domain.StockTargetMaterial:
			matRow, matErr := q.GetMaterialByIDForUpdate(ctx, input.TargetID)
			if matErr != nil {
				if errors.Is(matErr, pgx.ErrNoRows) {
					return domain.NewNotFoundError("Material não encontrado")
				}
				return domain.NewInternalError("Erro ao buscar material", matErr)
			}
			mat := mapSQLCMaterial(matRow)

			unitToUse := domain.MaterialInputUnit(mat.BaseUnit)
			if parsedUnit != nil {
				unitToUse = *parsedUnit
			}
			qtyBaseMilli, convErr := domain.ConvertMilliToBase(unitToUse, mat.BaseUnit, input.Quantity)
			if convErr != nil {
				return convErr
			}

			var (
				delta             int64
				newStock          int64
				newAvgCostMicro   = mat.AvgCostMicroCents
				unitCostSnapshot  pgtype.Int8
				totalCostSnapshot pgtype.Int8
			)

			switch input.MovementType {
			case domain.MovementPurchaseIn:
				if !mat.Active {
					return domain.NewConflictError("Material inativo não pode receber entrada de compra")
				}
				if qtyBaseMilli > math.MaxInt64-mat.CurrentStockMilli {
					return domain.NewValidationError("Saldo resultante excede o limite máximo suportado", nil)
				}
				calcAvg, avgErr := domain.CalculateWeightedAvgCostMicroCents(
					mat.CurrentStockMilli, mat.AvgCostMicroCents, qtyBaseMilli, *input.TotalCostCents,
				)
				if avgErr != nil {
					return avgErr
				}
				purchaseOnlyMicro, pErr := domain.CalculateWeightedAvgCostMicroCents(
					0, 0, qtyBaseMilli, *input.TotalCostCents,
				)
				if pErr != nil {
					return pErr
				}
				delta = qtyBaseMilli
				newStock = mat.CurrentStockMilli + qtyBaseMilli
				newAvgCostMicro = calcAvg
				totalCostSnapshot = pgtype.Int8{Int64: *input.TotalCostCents, Valid: true}
				unitCostSnapshot = pgtype.Int8{Int64: domain.MicroCentsToCentsRoundHalfUp(purchaseOnlyMicro), Valid: true}

			case domain.MovementLoss:
				if mat.AvailableStockMilli() < qtyBaseMilli {
					return &domain.Error{
						Code:    domain.CodeConflict,
						Message: "Saldo disponível insuficiente no material para registrar perda",
						Details: map[string]any{
							"available_milli": mat.AvailableStockMilli(),
							"requested_milli": qtyBaseMilli,
						},
					}
				}
				delta = -qtyBaseMilli
				newStock = mat.CurrentStockMilli - qtyBaseMilli
				lossMicro := domain.CalculateMaterialQuantityCostMicroCentsBig(qtyBaseMilli, mat.AvgCostMicroCents)
				lossCents, lossErr := domain.MicroCentsToCentsRoundHalfUpBig(lossMicro)
				if lossErr != nil {
					return lossErr
				}
				totalCostSnapshot = pgtype.Int8{Int64: lossCents, Valid: true}
				unitCostSnapshot = pgtype.Int8{Int64: mat.AvgUnitCostCents(), Valid: true}

			case domain.MovementAdjustment:
				if *input.AdjustmentDirection == domain.AdjustmentDirectionOut {
					if mat.AvailableStockMilli() < qtyBaseMilli {
						return &domain.Error{
							Code:    domain.CodeConflict,
							Message: "Saldo disponível insuficiente no material para ajuste de saída",
							Details: map[string]any{
								"available_milli": mat.AvailableStockMilli(),
								"requested_milli": qtyBaseMilli,
							},
						}
					}
					delta = -qtyBaseMilli
					newStock = mat.CurrentStockMilli - qtyBaseMilli
				} else {
					if qtyBaseMilli > math.MaxInt64-mat.CurrentStockMilli {
						return domain.NewValidationError("Saldo resultante excede o limite máximo suportado", nil)
					}
					delta = qtyBaseMilli
					newStock = mat.CurrentStockMilli + qtyBaseMilli
				}
			}

			updRow, updErr := q.UpdateMaterialStockAndCost(ctx, sqlc.UpdateMaterialStockAndCostParams{
				ID:                mat.ID,
				CurrentStockMilli: newStock,
				AvgCostMicroCents: newAvgCostMicro,
			})
			if updErr != nil {
				return domain.NewInternalError("Erro ao atualizar estoque do material", updErr)
			}
			updMat := mapSQLCMaterial(updRow)
			if delta < 0 && updMat.Active && updMat.IsLowStock() {
				alerts = append(alerts, domain.StockAlert{
					TargetType: domain.StockTargetMaterial,
					TargetID:   updMat.ID,
					Name:       updMat.Name,
					Unit:       string(updMat.BaseUnit),
					Available:  updMat.AvailableStockMilli(),
					MinStock:   updMat.MinStockMilli,
				})
			}

			mov, recErr := insertStockMovementWithAuthor(ctx, q, sqlc.CreateStockMovementParams{
				TargetType:     string(domain.StockTargetMaterial),
				TargetID:       mat.ID,
				MovementType:   string(input.MovementType),
				QuantityDelta:  delta,
				BalanceAfter:   newStock,
				UnitCostCents:  unitCostSnapshot,
				TotalCostCents: totalCostSnapshot,
				Reason:         strings.TrimSpace(input.Reason),
				CreatedBy:      pgtype.UUID{Bytes: actorID, Valid: true},
			})
			if recErr != nil {
				return recErr
			}
			created = mov

		case domain.StockTargetProductVariant:
			if parsedUnit != nil && *parsedUnit != domain.InputUnitUnity {
				return domain.NewValidationError("Variações de produto aceitam apenas unidade 'un'", map[string]any{
					"unit": "para product_variant informe 'un' ou omita o campo",
				})
			}
			if input.Quantity > math.MaxInt32 {
				return domain.NewValidationError("Quantidade excede o limite suportado", map[string]any{
					"quantity": "valor muito grande",
				})
			}

			varRow, varErr := q.GetProductVariantWithProductByIDForUpdate(ctx, input.TargetID)
			if varErr != nil {
				if errors.Is(varErr, pgx.ErrNoRows) {
					return domain.NewNotFoundError("Variante de produto não encontrada")
				}
				return domain.NewInternalError("Erro ao buscar variante de produto", varErr)
			}
			if varRow.ProductServiceType != string(domain.ServiceTypeReadyStock) {
				return domain.NewConflictError("Controle de saldo físico aplica-se apenas a produtos de pronta_entrega")
			}

			qty32 := int32(input.Quantity)
			avail32 := varRow.CurrentStock - varRow.ReservedStock
			var delta int64
			var newStock32 int32

			isOut := input.MovementType == domain.MovementLoss ||
				(input.MovementType == domain.MovementAdjustment && *input.AdjustmentDirection == domain.AdjustmentDirectionOut)

			if isOut {
				if avail32 < qty32 {
					return &domain.Error{
						Code:    domain.CodeConflict,
						Message: "Saldo disponível insuficiente na variante para baixa/perda",
						Details: map[string]any{
							"available": avail32,
							"requested": qty32,
						},
					}
				}
				delta = -input.Quantity
				newStock32 = varRow.CurrentStock - qty32
			} else {
				if int64(varRow.CurrentStock)+input.Quantity > math.MaxInt32 {
					return domain.NewValidationError("Saldo resultante excede o limite máximo suportado", nil)
				}
				delta = input.Quantity
				newStock32 = varRow.CurrentStock + qty32
			}

			if _, updErr := q.UpdateProductVariantCurrentStock(ctx, sqlc.UpdateProductVariantCurrentStockParams{
				ID:           varRow.ID,
				CurrentStock: newStock32,
			}); updErr != nil {
				return domain.NewInternalError("Erro ao atualizar estoque da variante", updErr)
			}

			newAvail := int64(newStock32 - varRow.ReservedStock)
			if delta < 0 && varRow.Active && varRow.ProductActive && newAvail <= int64(varRow.MinStock) {
				alerts = append(alerts, domain.StockAlert{
					TargetType: domain.StockTargetProductVariant,
					TargetID:   varRow.ID,
					Name:       fmt.Sprintf("%s — %s", varRow.ProductName, varRow.Name),
					Unit:       string(domain.BaseUnitUnity),
					Available:  newAvail,
					MinStock:   int64(varRow.MinStock),
				})
			}

			mov, recErr := insertStockMovementWithAuthor(ctx, q, sqlc.CreateStockMovementParams{
				TargetType:    string(domain.StockTargetProductVariant),
				TargetID:      varRow.ID,
				MovementType:  string(input.MovementType),
				QuantityDelta: delta,
				BalanceAfter:  int64(newStock32),
				Reason:        strings.TrimSpace(input.Reason),
				CreatedBy:     pgtype.UUID{Bytes: actorID, Valid: true},
			})
			if recErr != nil {
				return recErr
			}
			created = mov
		}
		return nil
	})
	if txErr != nil {
		return nil, nil, txErr
	}

	if alerts == nil {
		alerts = []domain.StockAlert{}
	}
	if len(alerts) > 0 {
		s.log.Warn("low stock detected after manual movement",
			slog.String("movement_id", created.ID.String()),
			slog.Int("alerts_count", len(alerts)),
		)
	}

	return &created, alerts, nil
}

// ListStockAlerts retorna todos os insumos e variações pronta-entrega ativos abaixo ou iguais ao mínimo.
func (s *InventoryService) ListStockAlerts(ctx context.Context) (materials []domain.StockAlert, variants []domain.StockAlert, err error) {
	matRows, err := s.queries.ListLowStockMaterials(ctx)
	if err != nil {
		return nil, nil, domain.NewInternalError("Erro ao consultar alertas de materiais", err)
	}
	varRows, err := s.queries.ListLowStockVariants(ctx)
	if err != nil {
		return nil, nil, domain.NewInternalError("Erro ao consultar alertas de variações", err)
	}

	materials = make([]domain.StockAlert, 0, len(matRows))
	for _, m := range matRows {
		dm := mapSQLCMaterial(m)
		materials = append(materials, domain.StockAlert{
			TargetType: domain.StockTargetMaterial,
			TargetID:   dm.ID,
			Name:       dm.Name,
			Unit:       string(dm.BaseUnit),
			Available:  dm.AvailableStockMilli(),
			MinStock:   dm.MinStockMilli,
		})
	}

	variants = make([]domain.StockAlert, 0, len(varRows))
	for _, v := range varRows {
		avail := int64(v.CurrentStock - v.ReservedStock)
		if avail < 0 {
			avail = 0
		}
		variants = append(variants, domain.StockAlert{
			TargetType: domain.StockTargetProductVariant,
			TargetID:   v.ID,
			Name:       fmt.Sprintf("%s — %s", v.ProductName, v.Name),
			Unit:       string(domain.BaseUnitUnity),
			Available:  avail,
			MinStock:   int64(v.MinStock),
		})
	}

	return materials, variants, nil
}

func insertStockMovementWithAuthor(ctx context.Context, q *sqlc.Queries, params sqlc.CreateStockMovementParams) (domain.StockMovement, error) {
	movID, idErr := uuid.NewV7()
	if idErr != nil {
		return domain.StockMovement{}, domain.NewInternalError("Erro ao gerar identificador da movimentação", idErr)
	}
	params.ID = movID

	row, err := q.CreateStockMovement(ctx, params)
	if err != nil {
		return domain.StockMovement{}, domain.NewInternalError("Erro ao gravar movimentação de estoque", err)
	}

	authorName := "Sistema"
	if params.CreatedBy.Valid {
		authorName = ""
		if userRow, userErr := q.GetUserByID(ctx, uuid.UUID(params.CreatedBy.Bytes)); userErr == nil {
			authorName = userRow.Name
		}
	}

	return mapSQLCStockMovement(
		row.ID, row.TargetType, row.TargetID, row.MovementType,
		row.QuantityDelta, row.BalanceAfter, row.UnitCostCents, row.TotalCostCents,
		row.Reason, row.OrderID, row.ProductionBatchID, row.CreatedBy, authorName, row.CreatedAt,
	), nil
}

func (s *InventoryService) loadRecipeItemsByRecipeIDs(ctx context.Context, q *sqlc.Queries, recipeIDs []uuid.UUID) (map[uuid.UUID][]domain.RecipeItem, error) {
	result := make(map[uuid.UUID][]domain.RecipeItem, len(recipeIDs))
	if len(recipeIDs) == 0 {
		return result, nil
	}

	rows, err := q.ListRecipeItemsByRecipeIDs(ctx, recipeIDs)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar insumos das receitas", err)
	}

	for _, r := range rows {
		result[r.RecipeID] = append(result[r.RecipeID], domain.RecipeItem{
			ID:                r.ID,
			RecipeID:          r.RecipeID,
			MaterialID:        r.MaterialID,
			MaterialName:      r.MaterialName,
			BaseUnit:          domain.MaterialBaseUnit(r.MaterialBaseUnit),
			QuantityMilli:     r.QuantityMilli,
			AvgCostMicroCents: r.MaterialAvgCostMicroCents,
			SortOrder:         int(r.SortOrder),
		})
	}
	return result, nil
}

func buildDomainRecipe(
	id, productID uuid.UUID,
	productName string,
	variantID uuid.UUID,
	variantName string,
	variantPriceCents int64,
	yieldUnits int,
	notes string,
	createdAt, updatedAt time.Time,
	items []domain.RecipeItem,
	targetMarginBps *int64,
) (domain.Recipe, error) {
	if items == nil {
		items = []domain.RecipeItem{}
	}

	itemCosts, batchCost, unitCost, marginCents, marginBps, suggestedPrice, err := domain.CalculateRecipeCosts(
		items, yieldUnits, variantPriceCents, targetMarginBps,
	)
	if err != nil {
		return domain.Recipe{}, err
	}

	enrichedItems := make([]domain.RecipeItem, len(items))
	for i, it := range items {
		it.ItemCostCents = itemCosts[i]
		enrichedItems[i] = it
	}

	return domain.Recipe{
		ID:                   id,
		ProductID:            productID,
		ProductName:          productName,
		ProductVariantID:     variantID,
		VariantName:          variantName,
		VariantPriceCents:    variantPriceCents,
		YieldUnits:           yieldUnits,
		Notes:                notes,
		BatchCostCents:       batchCost,
		UnitCostCents:        unitCost,
		EstimatedMarginCents: marginCents,
		EstimatedMarginBps:   marginBps,
		SuggestedPriceCents:  suggestedPrice,
		Items:                enrichedItems,
		CreatedAt:            createdAt.UTC(),
		UpdatedAt:            updatedAt.UTC(),
	}, nil
}

func mapMaterialDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgUniqueViolationCode:
			return domain.NewConflictError("Material com este nome já cadastrado")
		case pgForeignKeyViolationCode:
			return domain.NewNotFoundError("Fornecedor não encontrado")
		}
	}
	return domain.NewInternalError("Erro ao persistir material", err)
}

func mapSQLCSupplier(row sqlc.Supplier) domain.Supplier {
	return domain.Supplier{
		ID:          row.ID,
		Name:        row.Name,
		ContactName: row.ContactName,
		Phone:       row.Phone,
		Email:       row.Email,
		Notes:       row.Notes,
		Active:      row.Active,
		CreatedAt:   row.CreatedAt.UTC(),
		UpdatedAt:   row.UpdatedAt.UTC(),
	}
}

func mapSQLCMaterial(row sqlc.Material) domain.Material {
	var supID *uuid.UUID
	if row.SupplierID.Valid {
		parsed := uuid.UUID(row.SupplierID.Bytes)
		supID = &parsed
	}
	return domain.Material{
		ID:                 row.ID,
		SupplierID:         supID,
		Name:               row.Name,
		BaseUnit:           domain.MaterialBaseUnit(row.BaseUnit),
		CurrentStockMilli:  row.CurrentStockMilli,
		ReservedStockMilli: row.ReservedStockMilli,
		MinStockMilli:      row.MinStockMilli,
		AvgCostMicroCents:  row.AvgCostMicroCents,
		Active:             row.Active,
		CreatedAt:          row.CreatedAt.UTC(),
		UpdatedAt:          row.UpdatedAt.UTC(),
	}
}

func mapSQLCStockMovement(
	id uuid.UUID,
	targetType string,
	targetID uuid.UUID,
	movementType string,
	quantityDelta, balanceAfter int64,
	unitCostCents, totalCostCents pgtype.Int8,
	reason string,
	orderID, batchID pgtype.UUID,
	createdBy pgtype.UUID,
	createdByName string,
	createdAt time.Time,
) domain.StockMovement {
	var unitPtr, totalPtr *int64
	if unitCostCents.Valid {
		v := unitCostCents.Int64
		unitPtr = &v
	}
	if totalCostCents.Valid {
		v := totalCostCents.Int64
		totalPtr = &v
	}
	var orderPtr, batchPtr, createdByPtr *uuid.UUID
	if orderID.Valid {
		v := uuid.UUID(orderID.Bytes)
		orderPtr = &v
	}
	if batchID.Valid {
		v := uuid.UUID(batchID.Bytes)
		batchPtr = &v
	}
	if createdBy.Valid {
		v := uuid.UUID(createdBy.Bytes)
		createdByPtr = &v
	}

	return domain.StockMovement{
		ID:                id,
		TargetType:        domain.StockTargetType(targetType),
		TargetID:          targetID,
		MovementType:      domain.StockMovementType(movementType),
		QuantityDelta:     quantityDelta,
		BalanceAfter:      balanceAfter,
		UnitCostCents:     unitPtr,
		TotalCostCents:    totalPtr,
		Reason:            reason,
		OrderID:           orderPtr,
		ProductionBatchID: batchPtr,
		CreatedBy:         createdByPtr,
		CreatedByName:     createdByName,
		CreatedAt:         createdAt.UTC(),
	}
}

func calcPaginationOffset(page, pageSize int) (int32, error) {
	off := (int64(page) - 1) * int64(pageSize)
	if off < 0 || off > math.MaxInt32 {
		return 0, domain.NewValidationError("Página solicitada fora dos limites suportados", map[string]any{
			"page": "valor muito grande",
		})
	}
	return int32(off), nil
}

func clampInt32(v int) int32 {
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	if v < math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}
