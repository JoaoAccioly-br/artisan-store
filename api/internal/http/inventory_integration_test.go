package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/platform/db"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/storage"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type inventoryTestEnv struct {
	pool            *pgxpool.Pool
	router          http.Handler
	adminToken      string
	cozinhaToken    string
	atendenteToken  string
	entregadorToken string
}

func setupInventoryTestEnv(t *testing.T) *inventoryTestEnv {
	t.Helper()

	ctx := context.Background()
	connStr := setupPostgresContainer(t)

	pool, err := db.NewPool(ctx, connStr)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	require.NoError(t, db.MigrateUp(ctx, pool))

	hasher := security.NewArgon2idHasher(security.Argon2idParams{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	})

	var logBuf bytes.Buffer
	log := logger.NewWithWriter(&logBuf, "development", "debug")

	uploadDir := t.TempDir()
	localStorage, err := storage.NewLocalStorage(uploadDir, "http://localhost:8080/uploads")
	require.NoError(t, err)

	cfg := &config.Config{
		AppEnv:                "development",
		AllowedOrigins:        []string{"http://localhost:3000"},
		RateLimitRPM:          10000,
		JWTAccessSecret:       "inventory-e2e-integration-jwt-secret-32c",
		JWTAccessTTL:          15 * time.Minute,
		JWTRefreshTTL:         24 * time.Hour,
		SeedAdminName:         "Maria Confeiteira",
		SeedAdminEmail:        "admin@doceria.com",
		SeedAdminPassword:     "AdminPassword#123",
		StorageDriver:         config.StorageDriverLocal,
		StorageLocalDir:       uploadDir,
		StoragePublicURL:      "http://localhost:8080/uploads",
		StorageMaxUploadBytes: 1024,
	}

	require.NoError(t, db.SeedAdmin(ctx, pool, cfg, hasher, log))

	jwtMgr, err := security.NewJWTManager(cfg.JWTAccessSecret, cfg.JWTAccessTTL)
	require.NoError(t, err)

	authSvc, err := service.NewAuthService(pool, hasher, jwtMgr, cfg.JWTRefreshTTL, log)
	require.NoError(t, err)
	userSvc := service.NewUserService(pool, hasher)
	catalogSvc, err := service.NewCatalogService(pool, localStorage, cfg.StorageMaxUploadBytes, log)
	require.NoError(t, err)
	inventorySvc, err := service.NewInventoryService(pool, log)
	require.NoError(t, err)

	router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
		DB:             pool,
		JWTManager:     jwtMgr,
		Auth:           authSvc,
		Users:          userSvc,
		Catalog:        catalogSvc,
		Inventory:      inventorySvc,
		MaxUploadBytes: cfg.StorageMaxUploadBytes,
		UploadHandler:  localStorage.FileServerHandler("/uploads"),
	})

	loginUser := func(email, password string) string {
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/auth/login", "", map[string]string{
			"email":    email,
			"password": password,
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var resp oapi.LoginResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		return resp.AccessToken
	}

	adminToken := loginUser("admin@doceria.com", "AdminPassword#123")

	for _, u := range []struct {
		name  string
		email string
		role  string
	}{
		{name: "Ana Cozinha", email: "cozinha@doceria.com", role: "cozinha"},
		{name: "Carlos Atendente", email: "atendente@doceria.com", role: "atendente"},
		{name: "Pedro Entregador", email: "entregador@doceria.com", role: "entregador"},
	} {
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/users", adminToken, map[string]string{
			"name":     u.name,
			"email":    u.email,
			"password": "UserPassword#123",
			"role":     u.role,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
	}

	return &inventoryTestEnv{
		pool:            pool,
		router:          router,
		adminToken:      adminToken,
		cozinhaToken:    loginUser("cozinha@doceria.com", "UserPassword#123"),
		atendenteToken:  loginUser("atendente@doceria.com", "UserPassword#123"),
		entregadorToken: loginUser("entregador@doceria.com", "UserPassword#123"),
	}
}

func TestInventoryEndToEnd_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	env := setupInventoryTestEnv(t)
	router := env.router

	// Cria categoria + produto pronta_entrega + produto sob_encomenda para os testes de receitas, produção e alertas.
	rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/categories", env.adminToken, map[string]any{
		"name":   "Doces Finos",
		"active": true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var catResp oapi.CategoryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &catResp))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      uuid.UUID(catResp.Id).String(),
		"name":             "Brigadeiro Gourmet",
		"service_type":     "pronta_entrega",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{"name": "Caixa 4un", "price_cents": 2000, "current_stock": 10, "min_stock": 5, "active": true},
			{"name": "Unidade Inativa", "price_cents": 500, "current_stock": 0, "min_stock": 5, "active": false},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var readyProduct oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &readyProduct))
	require.Len(t, readyProduct.Variants, 2)
	readyVariantID := uuid.UUID(readyProduct.Variants[0].Id)
	inactiveVariantID := uuid.UUID(readyProduct.Variants[1].Id)

	// Produto inativo com variante pronta_entrega ativa (não deve aparecer em alertas nem aceitar produção).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      uuid.UUID(catResp.Id).String(),
		"name":             "Bolo Sazonal Inativo",
		"service_type":     "pronta_entrega",
		"active":           false,
		"available_online": false,
		"variants": []map[string]any{
			{"name": "Fatia", "price_cents": 1500, "current_stock": 0, "min_stock": 5, "active": true},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var inactiveProduct oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &inactiveProduct))
	inactiveProductVariantID := uuid.UUID(inactiveProduct.Variants[0].Id)

	// Produto sob_encomenda (não pode ter estoque físico movimentado, nem lote de produção, nem alerta).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      uuid.UUID(catResp.Id).String(),
		"name":             "Bolo Casamento",
		"service_type":     "sob_encomenda",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{"name": "2kg", "price_cents": 25000, "current_stock": 0, "min_stock": 5, "active": true},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var madeToOrderProduct oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &madeToOrderProduct))
	madeToOrderVariantID := uuid.UUID(madeToOrderProduct.Variants[0].Id)

	// 1. Suppliers: CRUD, paginação, search com escape de % e _, DELETE 409 com material vinculado e 204 após desvincular.
	var supplierID uuid.UUID
	t.Run("suppliers CRUD, LIKE escape and delete conflict", func(t *testing.T) {
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/suppliers", env.adminToken, map[string]any{
			"name":         "100% Cacau_Sul",
			"contact_name": "Roberto_100%",
			"phone":        "(11) 99999-0000",
			"email":        "vendas@cacausul.com.br",
			"notes":        "Fornecedor principal",
			"active":       true,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var sup1 oapi.SupplierResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sup1))
		supplierID = uuid.UUID(sup1.Id)

		// Outro fornecedor que NÃO deve dar match quando buscar por literal '%' ou '_'
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/suppliers", env.adminToken, map[string]any{
			"name":         "1000 CacauXSul",
			"contact_name": "Ana",
			"active":       false,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var sup2 oapi.SupplierResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sup2))
		sup2ID := uuid.UUID(sup2.Id)

		// Busca escapada por "%" -> retorna apenas sup1
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/suppliers?search=%25", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var listResp oapi.PaginatedSuppliersResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
		require.Len(t, listResp.Data, 1)
		assert.Equal(t, sup1.Id, listResp.Data[0].Id)

		// Busca escapada por "_" -> retorna apenas sup1
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/suppliers?search=_", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
		require.Len(t, listResp.Data, 1)
		assert.Equal(t, sup1.Id, listResp.Data[0].Id)

		// Paginação e filtro active=false
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/suppliers?active=false&page=1&page_size=1", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
		require.Len(t, listResp.Data, 1)
		assert.Equal(t, sup2.Id, listResp.Data[0].Id)
		assert.Equal(t, int64(1), listResp.Meta.TotalItems)

		// GET by ID e PATCH
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/suppliers/"+supplierID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/suppliers/"+supplierID.String(), env.adminToken, map[string]any{
			"notes": "Entrega às terças",
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var updatedSup oapi.SupplierResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &updatedSup))
		assert.Equal(t, "Entrega às terças", updatedSup.Notes)

		// Cria material vinculado a sup2 para testar DELETE 409 e depois clear_supplier + DELETE 204
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"supplier_id": sup2ID.String(),
			"name":        "Material Temporário",
			"unit":        "un",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var tmpMat oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tmpMat))

		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/suppliers/"+sup2ID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Desvincula supplier do material
		rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/materials/"+uuid.UUID(tmpMat.Id).String(), env.adminToken, map[string]any{
			"clear_supplier": true,
		})
		require.Equal(t, http.StatusOK, rec.Code)

		// Agora DELETE supplier retorna 204
		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/suppliers/"+sup2ID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code)

		// Remove material limpo (sem estoque/movimentos/receitas) -> 204
		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/materials/"+uuid.UUID(tmpMat.Id).String(), env.adminToken, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	// 2. Materials: criação em kg/l/g/ml/un, conversao de unidades, custo inicial, duplicidade 409, PATCH imutável base_unit, DELETE 409/204.
	var sugarID, chocolateID, milkID, boxID uuid.UUID
	t.Run("materials creation, unit conversion, case-insensitive duplicate and delete guards", func(t *testing.T) {
		// Açúcar criado em kg: 2kg iniciais por R$ 10,00 (1000 cents) -> base_unit='g', 2_000_000 milli, avg = 500_000 micro-cents/g
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"supplier_id":              supplierID.String(),
			"name":                     "Açúcar Refinado",
			"unit":                     "kg",
			"min_stock_milli":          500,  // 0.5 kg = 500g = 500_000 milli-g
			"initial_stock_milli":      2000, // 2 kg = 2_000_000 milli-g
			"initial_total_cost_cents": 1000, // R$ 10,00
			"active":                   true,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var sugar oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sugar))
		sugarID = uuid.UUID(sugar.Id)
		assert.Equal(t, oapi.MaterialBaseUnit("g"), sugar.BaseUnit)
		assert.Equal(t, int64(2_000_000), sugar.CurrentStockMilli)
		assert.Equal(t, int64(500_000), sugar.MinStockMilli)
		assert.Equal(t, int64(500_000), sugar.AvgUnitCostMicroCents)
		assert.Equal(t, int64(1), sugar.AvgUnitCostCents) // half-up de 0.5 cent/g = 1
		assert.False(t, sugar.LowStock)

		// Verifica movimento inicial automático no razão
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/stock/movements?target_type=material&target_id="+sugarID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var movs oapi.PaginatedStockMovementsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &movs))
		require.Len(t, movs.Data, 1)
		assert.Equal(t, oapi.StockMovementType("entrada_compra"), movs.Data[0].MovementType)
		assert.Equal(t, int64(2_000_000), movs.Data[0].QuantityDelta)
		assert.Equal(t, int64(2_000_000), movs.Data[0].BalanceAfter)

		// Duplicidade case-insensitive -> 409 CONFLICT
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name": "açúcar refinado",
			"unit": "g",
		})
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Chocolate em g (sem saldo inicial -> pode ser deletado se não usado, mas vamos usar em receita)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":            "Chocolate Belga 70%",
			"unit":            "g",
			"min_stock_milli": 100_000, // 100g
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var choc oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &choc))
		chocolateID = uuid.UUID(choc.Id)
		assert.Equal(t, oapi.MaterialBaseUnit("g"), choc.BaseUnit)
		assert.True(t, choc.LowStock)

		// Leite em litros -> base_unit='ml', 3L -> 3_000_000 milli-ml
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":                "Leite Integral",
			"unit":                "l",
			"min_stock_milli":     1000, // 1L = 1_000_000 ml milli
			"initial_stock_milli": 3000, // 3L
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var milk oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &milk))
		milkID = uuid.UUID(milk.Id)
		assert.Equal(t, oapi.MaterialBaseUnit("ml"), milk.BaseUnit)
		assert.Equal(t, int64(3_000_000), milk.CurrentStockMilli)
		assert.Equal(t, int64(1_000_000), milk.MinStockMilli)

		// Caixa em un (inativo para testar filtro de alertas)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":            "Embalagem 4un",
			"unit":            "un",
			"min_stock_milli": 50_000, // 50 un
			"active":          true,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var box oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &box))
		boxID = uuid.UUID(box.Id)
		assert.Equal(t, oapi.MaterialBaseUnit("un"), box.BaseUnit)

		// PATCH mantendo base_unit imutável ('g') e convertendo min_stock_milli em 'kg'
		rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/materials/"+sugarID.String(), env.adminToken, map[string]any{
			"unit":            "kg",
			"min_stock_milli": 1000, // 1 kg = 1_000_000 milli-g
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var updatedSugar oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &updatedSugar))
		assert.Equal(t, oapi.MaterialBaseUnit("g"), updatedSugar.BaseUnit)
		assert.Equal(t, int64(1_000_000), updatedSugar.MinStockMilli)

		// DELETE material com histórico de movimentação -> 409 CONFLICT
		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/materials/"+sugarID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Material limpo inativo para testar alertas + deleção
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":            "Essência Baunilha Inativa",
			"unit":            "ml",
			"min_stock_milli": 100_000,
			"active":          false,
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		// ListMaterials com filtros (supplier_id, low_stock_only, active, search)
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/materials?active=true&supplier_id="+supplierID.String()+"&search=A%C3%A7%C3%BAcar", env.cozinhaToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var matList oapi.PaginatedMaterialsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &matList))
		require.Len(t, matList.Data, 1)
		assert.Equal(t, sugar.Id, matList.Data[0].Id)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/materials?low_stock_only=true&active=true", env.cozinhaToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &matList))
		lowNames := make([]string, 0, len(matList.Data))
		for _, m := range matList.Data {
			lowNames = append(lowNames, m.Name)
		}
		assert.Contains(t, lowNames, "Chocolate Belga 70%")
		assert.Contains(t, lowNames, "Embalagem 4un")
		assert.NotContains(t, lowNames, "Açúcar Refinado")
		assert.NotContains(t, lowNames, "Essência Baunilha Inativa")
	})

	// 3. Recipes: PUT cria e substitui atomicamente, rejeita duplicado/incompatível, GET/LIST com recálculo após compra, simulação de margem, DELETE.
	t.Run("recipes upsert, validation, dynamic cost recalculation, margin simulation and delete", func(t *testing.T) {
		// Rejeita material duplicado -> 400
		rec := doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 3,
			"items": []map[string]any{
				{"material_id": sugarID.String(), "quantity_milli": 100_000},
				{"material_id": sugarID.String(), "quantity_milli": 50_000},
			},
		})
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		// Rejeita unidade incompatível (ml para Açúcar em g) -> 400
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 3,
			"items": []map[string]any{
				{"material_id": sugarID.String(), "quantity_milli": 100_000, "unit": "ml"},
			},
		})
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		// Cria receita inicial com 1 item
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 5,
			"notes":       "Versão 1",
			"items": []map[string]any{
				{"material_id": sugarID.String(), "quantity_milli": 500, "unit": "kg"}, // 500g
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var recV1 oapi.RecipeResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &recV1))
		assert.Equal(t, 5, recV1.YieldUnits)
		require.Len(t, recV1.Items, 1)
		assert.Equal(t, int64(500_000), recV1.Items[0].QuantityMilli)

		// Substitui atomicamente por nova receita (rendimento 3, 100g açúcar + 200g chocolate)
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 3,
			"notes":       "Versão 2",
			"items": []map[string]any{
				{"material_id": sugarID.String(), "quantity_milli": 100_000, "sort_order": 1},     // 100g
				{"material_id": chocolateID.String(), "quantity_milli": 200_000, "sort_order": 2}, // 200g
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var recV2 oapi.RecipeResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &recV2))
		assert.Equal(t, 3, recV2.YieldUnits)
		assert.Equal(t, "Versão 2", recV2.Notes)
		require.Len(t, recV2.Items, 2)
		// Chocolate ainda tem avg=0 -> custo só do açúcar: 100g * 500_000 micro/g = 50 centavos
		assert.Equal(t, int64(50), recV2.BatchCostCents)

		// DELETE material usado em receita (chocolate sem movimentos!) -> 409 CONFLICT
		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/materials/"+chocolateID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Compra Chocolate: 1kg (1000 milli-kg = 1_000_000g milli) por R$ 90,00 (9000 cents) -> avg = 9_000_000 micro-cents/g (9 cents/g)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":      "material",
			"target_id":        chocolateID.String(),
			"movement_type":    "entrada_compra",
			"quantity":         1000,
			"unit":             "kg",
			"total_cost_cents": 9000,
			"reason":           "NF-001",
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		// GET e LIST recalculam dinamicamente: 100g açúcar (50 cents) + 200g choc (1800 cents) = 1850 cents / 3 un = 617 cents/un
		// Com target_margin_bps=5000 (50%) -> suggested_price_cents = 617 * 2 = 1234
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/recipes/"+readyVariantID.String()+"?target_margin_bps=5000", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var recAfterBuy oapi.RecipeResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &recAfterBuy))
		assert.Equal(t, int64(1850), recAfterBuy.BatchCostCents)
		assert.Equal(t, int64(617), recAfterBuy.UnitCostCents)
		assert.Equal(t, int64(2000-617), recAfterBuy.EstimatedMarginCents)
		require.NotNil(t, recAfterBuy.SuggestedPriceCents)
		assert.Equal(t, int64(1234), *recAfterBuy.SuggestedPriceCents)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/recipes?target_margin_bps=5000", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var listRec oapi.PaginatedRecipesResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listRec))
		require.Len(t, listRec.Data, 1)
		assert.Equal(t, int64(1850), listRec.Data[0].BatchCostCents)

		// target_margin_bps inválido -> 400
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/recipes/"+readyVariantID.String()+"?target_margin_bps=10000", env.adminToken, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		// Receita temporária em outra variante para testar DELETE 204
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+inactiveVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items": []map[string]any{
				{"material_id": boxID.String(), "quantity_milli": 1000},
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)

		rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/recipes/"+inactiveVariantID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/recipes/"+inactiveVariantID.String(), env.adminToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	// 4. Stock Movements + RBAC ponta-a-ponta (admin, cozinha, atendente, entregador).
	t.Run("stock movements, weighted avg cost, RBAC and reserved stock protection", func(t *testing.T) {
		// RBAC: atendente e entregador bloqueados com 403 em rotas da Fase 4
		for _, tok := range []string{env.atendenteToken, env.entregadorToken} {
			for _, endpoint := range []struct {
				method string
				path   string
			}{
				{http.MethodGet, "/api/v1/admin/suppliers"},
				{http.MethodGet, "/api/v1/admin/materials"},
				{http.MethodGet, "/api/v1/admin/recipes"},
				{http.MethodGet, "/api/v1/admin/production/batches"},
				{http.MethodGet, "/api/v1/admin/stock/movements"},
				{http.MethodGet, "/api/v1/admin/stock/alerts"},
				{http.MethodPost, "/api/v1/admin/production/batches"},
				{http.MethodPost, "/api/v1/admin/stock/movements"},
			} {
				rec := doJSONRequest(t, router, endpoint.method, endpoint.path, tok, map[string]any{})
				assert.Equal(t, http.StatusForbidden, rec.Code, "endpoint=%s %s", endpoint.method, endpoint.path)
			}
		}

		// Cozinha bloqueada em CRUD suppliers / write materials / write recipes -> 403
		rec := doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/suppliers", env.cozinhaToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.cozinhaToken, map[string]any{
			"name": "Sal", "unit": "g",
		})
		assert.Equal(t, http.StatusForbidden, rec.Code)
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVariantID.String(), env.cozinhaToken, map[string]any{
			"yield_units": 1,
			"items":       []map[string]any{{"material_id": sugarID.String(), "quantity_milli": 1000}},
		})
		assert.Equal(t, http.StatusForbidden, rec.Code)

		// Cozinha bloqueada com 403 ao tentar entrada_compra ou ajuste
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.cozinhaToken, map[string]any{
			"target_type":      "material",
			"target_id":        sugarID.String(),
			"movement_type":    "entrada_compra",
			"quantity":         1000,
			"unit":             "kg",
			"total_cost_cents": 500,
		})
		assert.Equal(t, http.StatusForbidden, rec.Code)

		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.cozinhaToken, map[string]any{
			"target_type":          "material",
			"target_id":            sugarID.String(),
			"movement_type":        "ajuste",
			"adjustment_direction": "in",
			"quantity":             1000,
		})
		assert.Equal(t, http.StatusForbidden, rec.Code)

		// entrada_compra recalculando custo médio ponderado (Açúcar tinha 2kg a R$ 5,00/kg = 500_000 micro/g; compra +1kg a R$ 8,00 = 800 cents -> 3kg por 1800 cents = 600_000 micro/g)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":      "material",
			"target_id":        sugarID.String(),
			"movement_type":    "entrada_compra",
			"quantity":         1000,
			"unit":             "kg",
			"total_cost_cents": 800,
			"reason":           "NF-002",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var buyResp oapi.CreateStockMovementResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &buyResp))
		assert.Equal(t, int64(3_000_000), buyResp.Movement.BalanceAfter)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/materials/"+sugarID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var sugarAfterBuy oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sugarAfterBuy))
		assert.Equal(t, int64(600_000), sugarAfterBuy.AvgUnitCostMicroCents)

		// ajuste IN (+500g) e OUT (-500g)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":          "material",
			"target_id":            sugarID.String(),
			"movement_type":        "ajuste",
			"adjustment_direction": "in",
			"quantity":             500_000,
			"reason":               "Inventário",
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":          "material",
			"target_id":            sugarID.String(),
			"movement_type":        "ajuste",
			"adjustment_direction": "out",
			"quantity":             500_000,
			"reason":               "Correção",
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		// perda por cozinha (Leite: 3L -> perde 2.5L -> sobra 0.5L <= min 1L -> emite alerta!)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.cozinhaToken, map[string]any{
			"target_type":   "material",
			"target_id":     milkID.String(),
			"movement_type": "perda",
			"quantity":      2500,
			"unit":          "l",
			"reason":        "Leite azedou",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var lossResp oapi.CreateStockMovementResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &lossResp))
		assert.Equal(t, int64(-2_500_000), lossResp.Movement.QuantityDelta)
		assert.Equal(t, int64(500_000), lossResp.Movement.BalanceAfter)
		require.Len(t, lossResp.LowStockAlerts, 1)
		assert.Equal(t, milkID, uuid.UUID(lossResp.LowStockAlerts[0].TargetId))

		// Simula reserva em Leite (500_000 current, 200_000 reserved -> 300_000 available): perda de 400_000 deve retornar 409
		_, err := env.pool.Exec(ctx, "UPDATE materials SET reserved_stock_milli = 200000 WHERE id = $1", milkID)
		require.NoError(t, err)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.cozinhaToken, map[string]any{
			"target_type":   "material",
			"target_id":     milkID.String(),
			"movement_type": "perda",
			"quantity":      400_000,
			"reason":        "Tentativa invadir reserva",
		})
		assert.Equal(t, http.StatusConflict, rec.Code)
		_, err = env.pool.Exec(ctx, "UPDATE materials SET reserved_stock_milli = 0 WHERE id = $1", milkID)
		require.NoError(t, err)

		// Movimentação em product_variant pronta_entrega (ajuste in +2, perda -7 -> saldo 5 <= min_stock 5 -> alerta!)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":          "product_variant",
			"target_id":            readyVariantID.String(),
			"movement_type":        "ajuste",
			"adjustment_direction": "in",
			"quantity":             2,
			"unit":                 "un",
			"reason":               "Contagem física",
		})
		require.Equal(t, http.StatusCreated, rec.Code)

		// product_variant rejeita unit != 'un' -> 400
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.cozinhaToken, map[string]any{
			"target_type":   "product_variant",
			"target_id":     readyVariantID.String(),
			"movement_type": "perda",
			"quantity":      1,
			"unit":          "g",
		})
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		// product_variant sob_encomenda bloqueado -> 409
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":          "product_variant",
			"target_id":            madeToOrderVariantID.String(),
			"movement_type":        "ajuste",
			"adjustment_direction": "in",
			"quantity":             1,
		})
		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	// 5. Production Batches: produção válida com arredondamento teto, baixa/entrada no razão, alertas, rejeições e rollback atômico.
	t.Run("production batches execution, ceiling rounding, alerts and atomic rollback", func(t *testing.T) {
		// Saldo atual antes da produção:
		// Açúcar: 3_000_000 milli-g (3kg), min = 1_000_000, avg = 600_000 micro-cents/g
		// Chocolate: 1_000_000 milli-g (1kg), min = 100_000, avg = 9_000_000 micro-cents/g
		// Receita de readyVariantID: yield=3, Açúcar=100_000 (100g), Chocolate=200_000 (200g).
		// Produzindo 14 unidades pela cozinha:
		// Açúcar: ceil(100_000 * 14 / 3) = ceil(1_400_000 / 3) = 466_667 milli-g -> resta 2_533_333 milli-g
		// Chocolate: ceil(200_000 * 14 / 3) = ceil(2_800_000 / 3) = 933_334 milli-g -> resta 66_666 milli-g (<= min 100_000 -> alerta!)
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.cozinhaToken, map[string]any{
			"product_variant_id": readyVariantID.String(),
			"quantity_produced":  14,
			"notes":              "Lote da tarde",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var batchResp oapi.ProductionBatchResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &batchResp))
		assert.Equal(t, 14, batchResp.QuantityProduced)
		assert.Equal(t, "Lote da tarde", batchResp.Notes)
		assert.Equal(t, "Ana Cozinha", batchResp.ProducedByName)
		// Custo: 466_667 * 600_000 / 1000 = 280_000_200 micro (280.0002 cents)
		// + 933_334 * 9_000_000 / 1000 = 8_400_006_000 micro (8400.006 cents)
		// total = 8_680_006_200 micro -> half-up = 8680 cents
		assert.Equal(t, int64(8680), batchResp.TotalMaterialCostCents)
		require.Len(t, batchResp.LowStockAlerts, 1)
		assert.Equal(t, chocolateID.String(), uuid.UUID(batchResp.LowStockAlerts[0].TargetId).String())
		assert.Equal(t, int64(66_666), batchResp.LowStockAlerts[0].Available)

		// Verifica saldos atualizados de Açúcar, Chocolate e Variante (10 + 2 ajuste = 12 + 14 produzidas = 26)
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/materials/"+chocolateID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var chocAfter oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chocAfter))
		assert.Equal(t, int64(66_666), chocAfter.CurrentStockMilli)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/products/"+uuid.UUID(readyProduct.Id).String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var prodAfter oapi.ProductResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &prodAfter))
		assert.Equal(t, 26, prodAfter.Variants[0].CurrentStock)

		// Verifica movimentos do lote (2 saida_producao + 1 entrada_producao)
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/stock/movements?movement_type=saida_producao", env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var outMovs oapi.PaginatedStockMovementsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &outMovs))
		assert.GreaterOrEqual(t, len(outMovs.Data), 2)

		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/stock/movements?movement_type=entrada_producao&target_id="+readyVariantID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var inMovs oapi.PaginatedStockMovementsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &inMovs))
		require.Len(t, inMovs.Data, 1)
		assert.Equal(t, int64(14), inMovs.Data[0].QuantityDelta)
		assert.Equal(t, int64(26), inMovs.Data[0].BalanceAfter)
		require.NotNil(t, inMovs.Data[0].ProductionBatchId)
		assert.Equal(t, batchResp.Id, *inMovs.Data[0].ProductionBatchId)

		// GET batch by ID e LIST batches
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/production/batches/"+uuid.UUID(batchResp.Id).String(), env.cozinhaToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/production/batches?product_variant_id="+readyVariantID.String(), env.cozinhaToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var batchList oapi.PaginatedProductionBatchesResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &batchList))
		require.Len(t, batchList.Data, 1)

		// Tenta produzir 5 unidades (precisa de ~333g de chocolate, mas só tem 66.666g; açúcar tem bastante!)
		// Deve falhar com 409, details.shortages preenchido, e ZERO mutação no açúcar, chocolate ou variante!
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.cozinhaToken, map[string]any{
			"product_variant_id": readyVariantID.String(),
			"quantity_produced":  5,
		})
		require.Equal(t, http.StatusConflict, rec.Code)
		var errResp oapi.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
		assert.Equal(t, string(domain.CodeConflict), errResp.Error.Code)
		require.NotNil(t, errResp.Error.Details)
		shortagesRaw, ok := (*errResp.Error.Details)["shortages"].([]any)
		require.True(t, ok)
		require.Len(t, shortagesRaw, 1)
		shortageItem, ok := shortagesRaw[0].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, chocolateID.String(), shortageItem["material_id"])

		// Confirma zero mutação parcial no Açúcar (ainda 2_533_333)
		rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/materials/"+sugarID.String(), env.adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var sugarCheck oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sugarCheck))
		assert.Equal(t, int64(2_533_333), sugarCheck.CurrentStockMilli)

		// Rejeita sob_encomenda (409), variante inativa (409), produto inativo (409), variante sem receita (409)
		for _, badVarID := range []uuid.UUID{
			madeToOrderVariantID,
			inactiveVariantID,
			inactiveProductVariantID,
		} {
			rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.adminToken, map[string]any{
				"product_variant_id": badVarID.String(),
				"quantity_produced":  1,
			})
			assert.Equal(t, http.StatusConflict, rec.Code, "variant=%s", badVarID)
		}

		// Variante pronta_entrega ativa sem receita -> 409
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products/"+uuid.UUID(readyProduct.Id).String()+"/variants", env.adminToken, map[string]any{
			"name":          "Caixa 8un",
			"price_cents":   3800,
			"current_stock": 2,
			"min_stock":     5,
			"active":        true,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var noRecipeVar oapi.ProductVariantResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &noRecipeVar))

		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.adminToken, map[string]any{
			"product_variant_id": uuid.UUID(noRecipeVar.Id).String(),
			"quantity_produced":  1,
		})
		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	// 6. Stock Alerts: retorna apenas materiais ativos e variações pronta_entrega ativas (de produtos ativos) com disponível <= mínimo.
	t.Run("stock alerts filter active ready-stock targets below minimum", func(t *testing.T) {
		rec := doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/stock/alerts", env.cozinhaToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var alerts oapi.StockAlertsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &alerts))

		matNames := make([]string, 0, len(alerts.Materials))
		for _, m := range alerts.Materials {
			matNames = append(matNames, m.Name)
		}
		assert.Contains(t, matNames, "Chocolate Belga 70%")
		assert.Contains(t, matNames, "Leite Integral")
		assert.Contains(t, matNames, "Embalagem 4un")
		assert.NotContains(t, matNames, "Açúcar Refinado")
		assert.NotContains(t, matNames, "Essência Baunilha Inativa")

		varNames := make([]string, 0, len(alerts.Variants))
		for _, v := range alerts.Variants {
			varNames = append(varNames, v.Name)
		}
		assert.Contains(t, varNames, "Brigadeiro Gourmet — Caixa 8un")
		assert.NotContains(t, varNames, "Brigadeiro Gourmet — Caixa 4un")
		assert.NotContains(t, varNames, "Brigadeiro Gourmet — Unidade Inativa")
		assert.NotContains(t, varNames, "Bolo Sazonal Inativo — Fatia")
		assert.NotContains(t, varNames, "Bolo Casamento — 2kg")
	})

	// 7. Integridade catálogo/estoque, sort_order=0, insumo inativo e ausência de alerta falso em compra.
	t.Run("cross-domain delete protection, sort_order 0, inactive materials and purchase alerts", func(t *testing.T) {
		// Produto e variante que possuem histórico em stock_movements não podem ser deletados -> 409
		rec := doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/products/"+uuid.UUID(readyProduct.Id).String(), env.adminToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		rec = doJSONRequest(t, router, http.MethodDelete, fmt.Sprintf("/api/v1/admin/products/%s/variants/%s", uuid.UUID(readyProduct.Id), readyVariantID), env.adminToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Cria insumo inativo (para testar bloqueio em receita, compra e lote) e um ativo com min alto (para testar compra sem falso alerta)
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":            "Corante Descontinuado",
			"unit":            "ml",
			"min_stock_milli": 100_000,
			"active":          false,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var inactiveMat oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &inactiveMat))
		inactiveMatID := uuid.UUID(inactiveMat.Id)

		// Rejeita entrada_compra em insumo inativo -> 409
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":      "material",
			"target_id":        inactiveMatID.String(),
			"movement_type":    "entrada_compra",
			"quantity":         10_000,
			"total_cost_cents": 500,
		})
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Rejeita insumo inativo ao cadastrar receita -> 409
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+inactiveVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items": []map[string]any{
				{"material_id": inactiveMatID.String(), "quantity_milli": 5_000},
			},
		})
		assert.Equal(t, http.StatusConflict, rec.Code)

		// Preserva sort_order=0 explicitamente em UpsertRecipe
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+madeToOrderVariantID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items": []map[string]any{
				{"material_id": boxID.String(), "quantity_milli": 1000, "sort_order": 5},
				{"material_id": sugarID.String(), "quantity_milli": 10_000, "sort_order": 0},
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)
		var zeroSortRec oapi.RecipeResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &zeroSortRec))
		require.Len(t, zeroSortRec.Items, 2)
		assert.Equal(t, 0, zeroSortRec.Items[0].SortOrder)
		assert.Equal(t, sugarID, uuid.UUID(zeroSortRec.Items[0].MaterialId))
		assert.Equal(t, 5, zeroSortRec.Items[1].SortOrder)

		// Compra parcial em insumo ainda abaixo do mínimo (boxID tem 0 / min 50_000; compra 10_000 -> fica 10_000 <= 50_000)
		// NÃO deve emitir low_stock_alerts em operação de entrada (delta > 0).
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
			"target_type":      "material",
			"target_id":        boxID.String(),
			"movement_type":    "entrada_compra",
			"quantity":         10_000,
			"total_cost_cents": 2000,
			"reason":           "Compra parcial",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var partialBuy oapi.CreateStockMovementResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &partialBuy))
		assert.Empty(t, partialBuy.LowStockAlerts)
	})
}

func TestInventoryConcurrency_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	env := setupInventoryTestEnv(t)
	router := env.router

	// Setup: Categoria, Produto pronta_entrega, 2 Materiais (Açúcar compartilhado com reserva e Manteiga), e Receita.
	rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/categories", env.adminToken, map[string]any{
		"name":   "Concorrência",
		"active": true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var catResp oapi.CategoryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &catResp))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      uuid.UUID(catResp.Id).String(),
		"name":             "Bolo Concorrente",
		"service_type":     "pronta_entrega",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{"name": "Padrão", "price_cents": 3000, "current_stock": 0, "min_stock": 0, "active": true},
			{"name": "Mini", "price_cents": 1500, "current_stock": 0, "min_stock": 0, "active": true},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var prodResp oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &prodResp))
	variant1ID := uuid.UUID(prodResp.Variants[0].Id)
	variant2ID := uuid.UUID(prodResp.Variants[1].Id)

	// Cenário A: 10 goroutines competem para produzir a última quantidade disponível de Açúcar (400g físico, 50g reservado -> 350g disponível; cada lote consome 100g -> exatamente 3 lotes devem passar).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
		"name":                     "Açúcar Concorrente",
		"unit":                     "g",
		"initial_stock_milli":      400_000,
		"initial_total_cost_cents": 200,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var sugarResp oapi.MaterialResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sugarResp))
	sugarID := uuid.UUID(sugarResp.Id)

	_, err := env.pool.Exec(ctx, "UPDATE materials SET reserved_stock_milli = 50000 WHERE id = $1", sugarID)
	require.NoError(t, err)

	rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+variant1ID.String(), env.adminToken, map[string]any{
		"yield_units": 1,
		"items": []map[string]any{
			{"material_id": sugarID.String(), "quantity_milli": 100_000},
		},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	t.Run("concurrent production batches respect available stock without deadlocks or over-consumption", func(t *testing.T) {
		const workers = 10
		statuses := make([]int, workers)
		bodies := make([]string, workers)

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(workers)

		for i := range workers {
			go func(idx int) {
				defer wg.Done()
				<-start

				payload, _ := json.Marshal(map[string]any{
					"product_variant_id": variant1ID.String(),
					"quantity_produced":  1,
					"notes":              fmt.Sprintf("worker-%d", idx),
				})
				req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/production/batches", bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+env.cozinhaToken)
				r := httptest.NewRecorder()
				router.ServeHTTP(r, req)
				statuses[idx] = r.Code
				bodies[idx] = r.Body.String()
			}(i)
		}

		close(start)
		wg.Wait()

		var createdCount, conflictCount int
		for i, code := range statuses {
			switch code {
			case http.StatusCreated:
				createdCount++
			case http.StatusConflict:
				conflictCount++
			default:
				t.Fatalf("unexpected status %d for worker %d: %s", code, i, bodies[i])
			}
		}

		assert.Equal(t, 3, createdCount, "exactly 3 batches should succeed from 350g available")
		assert.Equal(t, 7, conflictCount, "exactly 7 batches should fail with 409 conflict")

		var currentMilli, reservedMilli int64
		err := env.pool.QueryRow(ctx, "SELECT current_stock_milli, reserved_stock_milli FROM materials WHERE id = $1", sugarID).Scan(&currentMilli, &reservedMilli)
		require.NoError(t, err)
		assert.Equal(t, int64(100_000), currentMilli)
		assert.Equal(t, int64(50_000), reservedMilli)
		assert.GreaterOrEqual(t, currentMilli, reservedMilli)
		assert.GreaterOrEqual(t, reservedMilli, int64(0))

		var varStock int32
		err = env.pool.QueryRow(ctx, "SELECT current_stock FROM product_variants WHERE id = $1", variant1ID).Scan(&varStock)
		require.NoError(t, err)
		assert.Equal(t, int32(3), varStock)

		var sumMatDelta int64
		err = env.pool.QueryRow(ctx,
			"SELECT COALESCE(SUM(quantity_delta), 0) FROM stock_movements WHERE target_type = 'material' AND target_id = $1 AND movement_type = 'saida_producao'",
			sugarID,
		).Scan(&sumMatDelta)
		require.NoError(t, err)
		assert.Equal(t, int64(-300_000), sumMatDelta)

		var sumVarDelta int64
		err = env.pool.QueryRow(ctx,
			"SELECT COALESCE(SUM(quantity_delta), 0) FROM stock_movements WHERE target_type = 'product_variant' AND target_id = $1 AND movement_type = 'entrada_producao'",
			variant1ID,
		).Scan(&sumVarDelta)
		require.NoError(t, err)
		assert.Equal(t, int64(3), sumVarDelta)
	})

	// Cenário B: Concorrência mista entre lotes de produção (50g) e perdas manuais (50g) sobre 200g de Manteiga.
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
		"name":                     "Manteiga Concorrente",
		"unit":                     "g",
		"initial_stock_milli":      200_000,
		"initial_total_cost_cents": 800,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var butterResp oapi.MaterialResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &butterResp))
	butterID := uuid.UUID(butterResp.Id)

	rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+variant2ID.String(), env.adminToken, map[string]any{
		"yield_units": 1,
		"items": []map[string]any{
			{"material_id": butterID.String(), "quantity_milli": 50_000},
		},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	t.Run("mixed concurrent production batches and manual loss movements preserve ledger consistency", func(t *testing.T) {
		const batchWorkers = 4
		const lossWorkers = 4
		const totalWorkers = batchWorkers + lossWorkers

		statuses := make([]int, totalWorkers)
		isBatch := make([]bool, totalWorkers)
		bodies := make([]string, totalWorkers)

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(totalWorkers)

		for i := range totalWorkers {
			go func(idx int) {
				defer wg.Done()
				<-start

				var path string
				var payload []byte
				if idx < batchWorkers {
					isBatch[idx] = true
					path = "/api/v1/admin/production/batches"
					payload, _ = json.Marshal(map[string]any{
						"product_variant_id": variant2ID.String(),
						"quantity_produced":  1,
					})
				} else {
					path = "/api/v1/admin/stock/movements"
					payload, _ = json.Marshal(map[string]any{
						"target_type":   "material",
						"target_id":     butterID.String(),
						"movement_type": "perda",
						"quantity":      50_000,
						"reason":        "Descarte concorrente",
					})
				}

				req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+env.cozinhaToken)
				r := httptest.NewRecorder()
				router.ServeHTTP(r, req)
				statuses[idx] = r.Code
				bodies[idx] = r.Body.String()
			}(i)
		}

		close(start)
		wg.Wait()

		var batchesOK, lossesOK, conflicts int
		for i, code := range statuses {
			switch code {
			case http.StatusCreated:
				if isBatch[i] {
					batchesOK++
				} else {
					lossesOK++
				}
			case http.StatusConflict:
				conflicts++
			default:
				t.Fatalf("unexpected status %d for worker %d: %s", code, i, bodies[i])
			}
		}

		assert.Equal(t, 4, batchesOK+lossesOK, "exactly 4 total operations of 50g should succeed on 200g stock")
		assert.Equal(t, 4, conflicts, "remaining 4 operations must conflict")

		var currentMilli, reservedMilli int64
		err := env.pool.QueryRow(ctx, "SELECT current_stock_milli, reserved_stock_milli FROM materials WHERE id = $1", butterID).Scan(&currentMilli, &reservedMilli)
		require.NoError(t, err)
		assert.Equal(t, int64(0), currentMilli)
		assert.Equal(t, int64(0), reservedMilli)

		var varStock int32
		err = env.pool.QueryRow(ctx, "SELECT current_stock FROM product_variants WHERE id = $1", variant2ID).Scan(&varStock)
		require.NoError(t, err)
		assert.Equal(t, int32(batchesOK), varStock)

		// Soma exata dos deltas negativos (saida_producao + perda) == -200_000
		var sumOut int64
		err = env.pool.QueryRow(ctx,
			"SELECT COALESCE(SUM(quantity_delta), 0) FROM stock_movements WHERE target_type = 'material' AND target_id = $1 AND movement_type IN ('saida_producao', 'perda')",
			butterID,
		).Scan(&sumOut)
		require.NoError(t, err)
		assert.Equal(t, int64(-200_000), sumOut)

		var sumProdIn int64
		err = env.pool.QueryRow(ctx,
			"SELECT COALESCE(SUM(quantity_delta), 0) FROM stock_movements WHERE target_type = 'product_variant' AND target_id = $1 AND movement_type = 'entrada_producao'",
			variant2ID,
		).Scan(&sumProdIn)
		require.NoError(t, err)
		assert.Equal(t, int64(batchesOK), sumProdIn)
	})

	// Cenário C: Deadlock-free multi-material — Receita A [matX, matY] vs Receita B [matY, matX] + UpsertRecipe concorrente.
	t.Run("multi-material inverted recipe orders and concurrent recipe upserts never deadlock", func(t *testing.T) {
		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
			"category_id":      uuid.UUID(catResp.Id).String(),
			"name":             "Torta Multi-Insumo",
			"service_type":     "pronta_entrega",
			"active":           true,
			"available_online": true,
			"variants": []map[string]any{
				{"name": "Sabor A", "price_cents": 2000, "current_stock": 0, "active": true},
				{"name": "Sabor B", "price_cents": 2000, "current_stock": 0, "active": true},
			},
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var multiProd oapi.ProductResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &multiProd))
		varAID := uuid.UUID(multiProd.Variants[0].Id)
		varBID := uuid.UUID(multiProd.Variants[1].Id)

		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":                     "Farinha Deadlock",
			"unit":                     "g",
			"initial_stock_milli":      500_000,
			"initial_total_cost_cents": 500,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var matX oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &matX))
		matXID := uuid.UUID(matX.Id)

		rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
			"name":                     "Cacau Deadlock",
			"unit":                     "g",
			"initial_stock_milli":      500_000,
			"initial_total_cost_cents": 1000,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var matY oapi.MaterialResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &matY))
		matYID := uuid.UUID(matY.Id)

		// Receita A lista [matX, matY]; Receita B lista na ordem inversa [matY, matX]
		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+varAID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items": []map[string]any{
				{"material_id": matXID.String(), "quantity_milli": 50_000, "sort_order": 1},
				{"material_id": matYID.String(), "quantity_milli": 50_000, "sort_order": 2},
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)

		rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+varBID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items": []map[string]any{
				{"material_id": matYID.String(), "quantity_milli": 50_000, "sort_order": 1},
				{"material_id": matXID.String(), "quantity_milli": 50_000, "sort_order": 2},
			},
		})
		require.Equal(t, http.StatusOK, rec.Code)

		const prodWorkers = 10 // 5 para varA + 5 para varB (total 500g / 50g = 10 lotes possíveis)
		const upsertWorkers = 2
		total := prodWorkers + upsertWorkers
		statuses := make([]int, total)
		bodies := make([]string, total)

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(total)

		for i := range total {
			go func(idx int) {
				defer wg.Done()
				<-start

				var req *http.Request
				if idx < prodWorkers {
					varID := varAID
					if idx%2 == 1 {
						varID = varBID
					}
					payload, _ := json.Marshal(map[string]any{
						"product_variant_id": varID.String(),
						"quantity_produced":  1,
					})
					req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/production/batches", bytes.NewReader(payload))
					req.Header.Set("Authorization", "Bearer "+env.cozinhaToken)
				} else {
					payload, _ := json.Marshal(map[string]any{
						"yield_units": 1,
						"items": []map[string]any{
							{"material_id": matYID.String(), "quantity_milli": 50_000, "sort_order": 1},
							{"material_id": matXID.String(), "quantity_milli": 50_000, "sort_order": 2},
						},
					})
					req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/recipes/"+varBID.String(), bytes.NewReader(payload))
					req.Header.Set("Authorization", "Bearer "+env.adminToken)
				}
				req.Header.Set("Content-Type", "application/json")
				r := httptest.NewRecorder()
				router.ServeHTTP(r, req)
				statuses[idx] = r.Code
				bodies[idx] = r.Body.String()
			}(i)
		}

		close(start)
		wg.Wait()

		created := 0
		for i := range prodWorkers {
			if statuses[i] == http.StatusCreated {
				created++
			} else {
				t.Fatalf("unexpected batch status %d (worker %d): %s", statuses[i], i, bodies[i])
			}
		}
		for i := prodWorkers; i < total; i++ {
			assert.Equal(t, http.StatusOK, statuses[i], "upsert worker %d body: %s", i, bodies[i])
		}
		assert.Equal(t, prodWorkers, created)

		var remX, remY int64
		require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock_milli FROM materials WHERE id = $1", matXID).Scan(&remX))
		require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock_milli FROM materials WHERE id = $1", matYID).Scan(&remY))
		assert.Equal(t, int64(0), remX)
		assert.Equal(t, int64(0), remY)
	})
}
