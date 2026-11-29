package http_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/platform/db"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/storage"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type ordersTestEnv struct {
	pool            *pgxpool.Pool
	router          http.Handler
	broker          *realtime.InMemoryBroker
	worker          *service.ReservationWorker
	adminToken      string
	atendenteToken  string
	cozinhaToken    string
	entregadorToken string
}

func setupOrdersTestEnv(t *testing.T) *ordersTestEnv {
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
		AppEnv:                        "development",
		AllowedOrigins:                []string{"http://localhost:3000"},
		RateLimitRPM:                  10000,
		AuthRateLimitRPM:              1000,
		PublicOrderRateLimitRPM:       1000,
		JWTAccessSecret:               "orders-e2e-integration-jwt-secret-32c",
		JWTAccessTTL:                  15 * time.Minute,
		JWTRefreshTTL:                 24 * time.Hour,
		SeedAdminName:                 "Maria Confeiteira",
		SeedAdminEmail:                "admin@doceria.com",
		SeedAdminPassword:             "AdminPassword#123",
		StorageDriver:                 config.StorageDriverLocal,
		StorageLocalDir:               uploadDir,
		StoragePublicURL:              "http://localhost:8080/uploads",
		StorageMaxUploadBytes:         1024,
		PixReservationTTL:             15 * time.Minute,
		ReservationExpirationInterval: 30 * time.Second,
		SSEHeartbeatInterval:          100 * time.Millisecond,
		SSEClientBufferSize:           64,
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

	broker := realtime.NewInMemoryBroker(
		realtime.WithBufferSize(cfg.SSEClientBufferSize),
		realtime.WithLogger(log),
	)
	t.Cleanup(func() {
		require.NoError(t, broker.Close())
	})

	bridge := apphttp.NewOrderEventBridge(broker, log)
	orderSvc, err := service.NewOrderService(pool, bridge, service.OrderServiceConfig{
		DefaultPixReservationTTL: cfg.PixReservationTTL,
	}, log)
	require.NoError(t, err)
	deliverySvc, err := service.NewDeliveryService(pool, bridge, log)
	require.NoError(t, err)

	worker, err := service.NewReservationWorker(pool, bridge, service.ReservationWorkerConfig{
		Interval:  cfg.ReservationExpirationInterval,
		BatchSize: 50,
	}, log)
	require.NoError(t, err)

	router := apphttp.NewRouter(cfg, log, apphttp.RouterDeps{
		DB:                   pool,
		JWTManager:           jwtMgr,
		Auth:                 authSvc,
		Users:                userSvc,
		Catalog:              catalogSvc,
		Inventory:            inventorySvc,
		Orders:               orderSvc,
		Deliveries:           deliverySvc,
		Realtime:             broker,
		SSEHeartbeatInterval: cfg.SSEHeartbeatInterval,
		MaxUploadBytes:       cfg.StorageMaxUploadBytes,
		UploadHandler:        localStorage.FileServerHandler("/uploads"),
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
		{name: "Carlos Atendente", email: "atendente@doceria.com", role: "atendente"},
		{name: "Ana Cozinha", email: "cozinha@doceria.com", role: "cozinha"},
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

	return &ordersTestEnv{
		pool:            pool,
		router:          router,
		broker:          broker,
		worker:          worker,
		adminToken:      adminToken,
		atendenteToken:  loginUser("atendente@doceria.com", "UserPassword#123"),
		cozinhaToken:    loginUser("cozinha@doceria.com", "UserPassword#123"),
		entregadorToken: loginUser("entregador@doceria.com", "UserPassword#123"),
	}
}

func doPublicOrderRequest(t *testing.T, router http.Handler, idempotencyKey string, body any) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/orders", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

type capturedSSEEvent struct {
	ID   string
	Type string
	Data string
}

func TestOrdersEndToEnd_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	env := setupOrdersTestEnv(t)
	router := env.router

	// Inicia servidor HTTP real para testar streaming SSE completo com net/http.
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)

	sseCtx, sseCancel := context.WithCancel(context.Background())
	defer sseCancel()

	sseReq, err := http.NewRequestWithContext(sseCtx, http.MethodGet, srv.URL+"/api/v1/admin/orders/stream", nil)
	require.NoError(t, err)
	sseReq.Header.Set("Authorization", "Bearer "+env.adminToken)

	sseResp, err := srv.Client().Do(sseReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, sseResp.StatusCode)
	assert.Contains(t, sseResp.Header.Get("Content-Type"), "text/event-stream")
	t.Cleanup(func() {
		_ = sseResp.Body.Close()
	})

	sseEventsCh := make(chan capturedSSEEvent, 64)
	go func() {
		scanner := bufio.NewScanner(sseResp.Body)
		var cur capturedSSEEvent
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				if cur.Type != "" {
					sseEventsCh <- cur
				}
				cur = capturedSSEEvent{}
				continue
			}
			switch {
			case strings.HasPrefix(line, "id: "):
				cur.ID = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				cur.Type = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				cur.Data = strings.TrimPrefix(line, "data: ")
			}
		}
	}()

	// Configura loja aberta com agendamento e todos os métodos de pagamento aceitos.
	rec := doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/settings", env.adminToken, map[string]any{
		"manual_status":               "open",
		"allow_scheduling":            true,
		"pix_reservation_ttl_minutes": 15,
		"accepted_payment_methods":    []string{"pix_online", "cartao_entrega", "dinheiro_entrega", "pagamento_retirada"},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// Cadastra zona de entrega ativa (taxa 0 para manter totais dos cenários existentes).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/delivery-zones", env.adminToken, map[string]any{
		"neighborhood":      "Centro",
		"cep_start":         "01000-000",
		"cep_end":           "01399-999",
		"fee_cents":         0,
		"estimated_minutes": 30,
		"active":            true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)

	// Cria categoria, material, produto pronta_entrega (com receita + lote) e produto sob_encomenda (com receita).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/categories", env.adminToken, map[string]any{
		"name": "Doces",
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var cat oapi.CategoryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cat))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
		"name":                     "Chocolate Belga",
		"unit":                     "g",
		"initial_stock_milli":      2_000_000, // 2000 g
		"initial_total_cost_cents": 20000,     // R$ 200,00 -> 10 centavos/g
		"min_stock_milli":          300_000,   // 300 g
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var chocMat oapi.MaterialResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chocMat))
	chocMatID := uuid.UUID(chocMat.Id)

	// Produto pronta_entrega: Brigadeiro (preço 3000, min_stock 2, 100g de chocolate por unidade -> custo 1000).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      cat.Id.String(),
		"name":             "Brigadeiro Gourmet",
		"service_type":     "pronta_entrega",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{
				"name":        "Caixa 6",
				"price_cents": 3000,
				"min_stock":   2,
				"active":      true,
			},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var readyProd oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &readyProd))
	readyVarID := uuid.UUID(readyProd.Variants[0].Id)

	rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+readyVarID.String(), env.adminToken, map[string]any{
		"yield_units": 1,
		"items": []map[string]any{
			{"material_id": chocMatID.String(), "quantity_milli": 100_000, "sort_order": 1},
		},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// Produz 5 unidades de pronta_entrega (consome 500g -> restam 1500g).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.cozinhaToken, map[string]any{
		"product_variant_id": readyVarID.String(),
		"quantity_produced":  5,
	})
	require.Equal(t, http.StatusCreated, rec.Code)

	// Produto sob_encomenda: Bolo Decorado (preço 15000, 500g de chocolate por unidade -> custo 5000).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      cat.Id.String(),
		"name":             "Bolo Decorado",
		"service_type":     "sob_encomenda",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{
				"name":        "1 kg",
				"price_cents": 15000,
				"active":      true,
			},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var madeProd oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &madeProd))
	madeVarID := uuid.UUID(madeProd.Variants[0].Id)

	rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+madeVarID.String(), env.adminToken, map[string]any{
		"yield_units": 1,
		"items": []map[string]any{
			{"material_id": chocMatID.String(), "quantity_milli": 500_000, "sort_order": 1},
		},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// 1) Validação de Idempotency-Key ausente e troco insuficiente.
	rec = doPublicOrderRequest(t, router, "", map[string]any{
		"type":           "retirada",
		"customer_name":  "Ana",
		"customer_phone": "11999998888",
		"payment_method": "pix_online",
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = doPublicOrderRequest(t, router, "idem-cash-invalid-001", map[string]any{
		"type":             "entrega",
		"customer_name":    "Ana",
		"customer_phone":   "11999998888",
		"payment_method":   "dinheiro_entrega",
		"change_for_cents": 1000,
		"delivery_address": map[string]any{
			"street": "Rua A", "number": "10", "neighborhood": "Centro", "city": "SP", "state": "SP", "zip_code": "01001-000",
		},
		"items": []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// 2) Loja fechada bloqueia pedido imediato (409 STORE_CLOSED), mas permite agendado quando allow_scheduling=true.
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/settings", env.adminToken, map[string]any{
		"manual_status": "closed",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doPublicOrderRequest(t, router, "idem-closed-store-001", map[string]any{
		"type":           "retirada",
		"customer_name":  "Ana",
		"customer_phone": "11999998888",
		"payment_method": "pix_online",
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	assert.Equal(t, http.StatusConflict, rec.Code)
	var closedErr oapi.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &closedErr))
	require.NotNil(t, closedErr.Error.Details)
	assert.Equal(t, "STORE_CLOSED", (*closedErr.Error.Details)["reason"])

	futureTime := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	rec = doPublicOrderRequest(t, router, "idem-scheduled-closed-001", map[string]any{
		"type":           "retirada",
		"customer_name":  "Ana Agendada",
		"customer_phone": "11999998888",
		"payment_method": "pix_online",
		"scheduled_for":  futureTime,
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var scheduledPixOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &scheduledPixOrder))
	require.NotNil(t, scheduledPixOrder.ReservationExpiresAt)

	// Reabre loja.
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/settings", env.adminToken, map[string]any{
		"manual_status": "open",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// 3) Criação pública com Idempotency-Key (201), replay idêntico (200) e conflito de payload (409).
	pubPayload := map[string]any{
		"type":           "entrega",
		"customer_name":  "Maria Cliente",
		"customer_phone": "11988887777",
		"payment_method": "cartao_entrega",
		"delivery_address": map[string]any{
			"street": "Rua B", "number": "20", "neighborhood": "Bela Vista", "city": "SP", "state": "SP", "zip_code": "01310-000",
		},
		"items": []map[string]any{
			{"product_variant_id": readyVarID.String(), "quantity": 2},
			{"product_variant_id": madeVarID.String(), "quantity": 1},
		},
	}
	rec = doPublicOrderRequest(t, router, "idem-pub-order-0001", pubPayload)
	require.Equal(t, http.StatusCreated, rec.Code)
	var pubOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &pubOrder))
	assert.Equal(t, oapi.OrderStatusNovo, pubOrder.Status)
	assert.Equal(t, int64(21000), pubOrder.TotalCents) // 2*3000 + 1*15000
	assert.NotContains(t, rec.Body.String(), "unit_cost_snapshot_cents")

	// Replay idêntico -> 200 com mesmo ID e sem duplicar reserva.
	rec = doPublicOrderRequest(t, router, "idem-pub-order-0001", pubPayload)
	require.Equal(t, http.StatusOK, rec.Code)
	var replayOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &replayOrder))
	assert.Equal(t, pubOrder.Id, replayOrder.Id)

	// Mesma Idempotency-Key com payload diferente -> 409 IDEMPOTENCY_KEY_CONFLICT.
	pubPayloadDiff := map[string]any{
		"type":           "retirada",
		"customer_name":  "Maria Cliente",
		"customer_phone": "11988887777",
		"payment_method": "pagamento_retirada",
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	}
	rec = doPublicOrderRequest(t, router, "idem-pub-order-0001", pubPayloadDiff)
	assert.Equal(t, http.StatusConflict, rec.Code)
	var idempErr oapi.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &idempErr))
	require.NotNil(t, idempErr.Error.Details)
	assert.Equal(t, "IDEMPOTENCY_KEY_CONFLICT", (*idempErr.Error.Details)["reason"])

	// 4) Acompanhamento público via token válido e rejeição de token inválido.
	rec = doJSONRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/public/orders/%s?token=errado", pubOrder.Id), "", nil)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = doJSONRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/public/orders/%s?token=%s", pubOrder.Id, pubOrder.PublicToken), "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "unit_cost_snapshot_cents")

	// 5) Snapshot congelado: altera preço da variante e custo do material; pedido anterior deve manter snapshots originais.
	rec = doJSONRequest(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/admin/products/%s/variants/%s", readyProd.Id, readyVarID), env.adminToken, map[string]any{
		"price_cents": 9999,
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+pubOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var adminOrderDetail oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &adminOrderDetail))
	require.Len(t, adminOrderDetail.Items, 2)
	for _, it := range adminOrderDetail.Items {
		if uuid.UUID(it.ProductVariantId) == readyVarID {
			assert.Equal(t, int64(3000), it.PriceCents)
			assert.Equal(t, int64(1000), it.UnitCostSnapshotCents)
		} else {
			assert.Equal(t, int64(15000), it.PriceCents)
			assert.Equal(t, int64(5000), it.UnitCostSnapshotCents)
		}
	}

	// 6) RBAC de transições + confirmação com baixa efetiva (saida_pedido) e emissão de stock.low.
	// Cozinha tentando confirmar pedido -> 403 Forbidden.
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.cozinhaToken, map[string]any{
		"status": "confirmado",
	})
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Entregador tentando confirmar pedido -> 403 Forbidden.
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.entregadorToken, map[string]any{
		"status": "confirmado",
	})
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Atendente confirma pedido -> baixa efetiva deixa variante ready com available=1 (<= min_stock=2 -> stock.low).
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.atendenteToken, map[string]any{
		"status": "confirmado",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var confirmedOrder oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &confirmedOrder))
	assert.Equal(t, oapi.OrderStatusConfirmado, confirmedOrder.Status)
	assert.NotEmpty(t, confirmedOrder.LowStockAlerts)

	// Cozinha avança em_preparo -> pronto; entregador avança saiu_para_entrega -> entregue (mark_paid=true).
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.cozinhaToken, map[string]any{
		"status": "em_preparo",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.cozinhaToken, map[string]any{
		"status": "pronto",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.entregadorToken, map[string]any{
		"status": "saiu_para_entrega",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+pubOrder.Id.String()+"/status", env.entregadorToken, map[string]any{
		"status":    "entregue",
		"mark_paid": true,
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var deliveredOrder oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deliveredOrder))
	assert.Equal(t, oapi.OrderStatusEntregue, deliveredOrder.Status)
	assert.Equal(t, oapi.PaymentStatusPago, deliveredOrder.PaymentStatus)

	// 7) Criação via balcão + cancelamento pós-confirmação com restock vs loss.
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/orders", env.atendenteToken, map[string]any{
		"origin":         "balcao",
		"type":           "retirada",
		"customer_name":  "Cliente Balcão",
		"payment_method": "pagamento_retirada",
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var counterOrder oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &counterOrder))

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+counterOrder.Id.String()+"/status", env.atendenteToken, map[string]any{
		"status": "confirmado",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+counterOrder.Id.String()+"/status", env.cozinhaToken, map[string]any{
		"status": "em_preparo",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// Cancela com loss -> estoque continua baixado (registra movimentação 'perda').
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/orders/"+counterOrder.Id.String()+"/cancel", env.adminToken, map[string]any{
		"reason":       "Item queimou",
		"stock_action": "loss",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	var lossMovCount int
	require.NoError(t, env.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM stock_movements WHERE order_id = $1 AND movement_type = 'perda'",
		uuid.UUID(counterOrder.Id),
	).Scan(&lossMovCount))
	assert.Equal(t, 1, lossMovCount)

	// Cancela pedido confirmado com restock -> gera estorno_cancelamento para retornar saldo.
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/orders", env.atendenteToken, map[string]any{
		"origin":         "telefone",
		"type":           "retirada",
		"customer_name":  "Cliente Restock",
		"payment_method": "pagamento_retirada",
		"items":          []map[string]any{{"product_variant_id": readyVarID.String(), "quantity": 1}},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var restockOrder oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &restockOrder))

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+restockOrder.Id.String()+"/status", env.atendenteToken, map[string]any{
		"status": "confirmado",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/orders/"+restockOrder.Id.String()+"/cancel", env.atendenteToken, map[string]any{
		"reason":       "Cliente desistiu antes do preparo",
		"stock_action": "restock",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	var restockMovCount int
	require.NoError(t, env.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM stock_movements WHERE order_id = $1 AND movement_type = 'estorno_cancelamento'",
		uuid.UUID(restockOrder.Id),
	).Scan(&restockMovCount))
	assert.Equal(t, 1, restockMovCount)

	// Listagem administrativa com filtros e paginação.
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders?origin=balcao&status=cancelado&page=1&page_size=10", env.cozinhaToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var listResp oapi.PaginatedOrdersResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
	assert.GreaterOrEqual(t, len(listResp.Data), 1)

	// 8) Worker de expiração Pix: antecipa reservation_expires_at e roda ProcessExpiredOnce.
	_, err = env.pool.Exec(ctx,
		"UPDATE orders SET reservation_expires_at = NOW() - INTERVAL '2 minutes' WHERE id = $1",
		uuid.UUID(scheduledPixOrder.Id),
	)
	require.NoError(t, err)

	expiredCount, err := env.worker.ProcessExpiredOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, expiredCount)

	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+scheduledPixOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var expiredOrder oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &expiredOrder))
	assert.Equal(t, oapi.OrderStatusCancelado, expiredOrder.Status)
	assert.Equal(t, oapi.PaymentStatusExpirado, expiredOrder.PaymentStatus)

	// 9) Verifica se o stream SSE ao vivo recebeu order.created, order.updated, stock.low e order.expired.
	seenTypes := make(map[string]bool)
	deadline := time.After(3 * time.Second)
	for !seenTypes["order.created"] || !seenTypes["order.updated"] || !seenTypes["stock.low"] || !seenTypes["order.expired"] {
		select {
		case ev := <-sseEventsCh:
			assert.NotEmpty(t, ev.ID)
			assert.True(t, json.Valid([]byte(ev.Data)), "invalid SSE JSON payload for %s", ev.Type)
			seenTypes[ev.Type] = true
		case <-deadline:
			t.Fatalf("timed out waiting for SSE events; seen=%v", seenTypes)
		}
	}
}

func TestOrdersConcurrency_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de concorrência com Docker no modo -short")
	}

	ctx := context.Background()
	env := setupOrdersTestEnv(t)
	router := env.router

	rec := doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/settings", env.adminToken, map[string]any{
		"manual_status":            "open",
		"accepted_payment_methods": []string{"pix_online"},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/categories", env.adminToken, map[string]any{
		"name": "Concorrência",
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var cat oapi.CategoryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cat))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
		"name":                     "Farinha Concorrência",
		"unit":                     "g",
		"initial_stock_milli":      2_000_000, // 2000 g
		"initial_total_cost_cents": 2000,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var mat oapi.MaterialResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &mat))
	matID := uuid.UUID(mat.Id)

	// Subteste 1: múltiplos pedidos concorrentes disputando as últimas 5 unidades de variante pronta_entrega.
	t.Run("pronta_entrega variant last units race prevents overselling", func(t *testing.T) {
		resp := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
			"category_id":      cat.Id.String(),
			"name":             "Torta Vitrine",
			"service_type":     "pronta_entrega",
			"active":           true,
			"available_online": true,
			"variants": []map[string]any{
				{"name": "Fatia", "price_cents": 1800, "active": true},
			},
		})
		require.Equal(t, http.StatusCreated, resp.Code)
		var prod oapi.ProductResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &prod))
		varID := uuid.UUID(prod.Variants[0].Id)

		resp = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+varID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items":       []map[string]any{{"material_id": matID.String(), "quantity_milli": 100_000, "sort_order": 1}},
		})
		require.Equal(t, http.StatusOK, resp.Code)

		// Produz 5 unidades (consome 500g de Farinha -> restam 1500g).
		resp = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.cozinhaToken, map[string]any{
			"product_variant_id": varID.String(),
			"quantity_produced":  5,
		})
		require.Equal(t, http.StatusCreated, resp.Code)

		// 12 compradores pedem 2 unidades simultaneamente (apenas 2 pedidos podem ter sucesso = 4 unidades reservadas).
		const workers = 12
		codes := make([]int, workers)
		bodies := make([]string, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(workers)

		for i := range workers {
			go func(idx int) {
				defer wg.Done()
				<-start
				r := doPublicOrderRequest(t, router, fmt.Sprintf("race-ready-%02d-%s", idx, uuid.NewString()), map[string]any{
					"type":           "retirada",
					"customer_name":  fmt.Sprintf("Cliente %d", idx),
					"customer_phone": "11999990000",
					"payment_method": "pix_online",
					"items":          []map[string]any{{"product_variant_id": varID.String(), "quantity": 2}},
				})
				codes[idx] = r.Code
				bodies[idx] = r.Body.String()
			}(i)
		}

		close(start)
		wg.Wait()

		var created, conflicts int
		for i := range workers {
			switch codes[i] {
			case http.StatusCreated:
				created++
			case http.StatusConflict:
				conflicts++
			default:
				t.Fatalf("unexpected status %d for worker %d: %s", codes[i], i, bodies[i])
			}
		}
		assert.Equal(t, 2, created)
		assert.Equal(t, 10, conflicts)

		var currentStock, reservedStock int
		require.NoError(t, env.pool.QueryRow(ctx,
			"SELECT current_stock, reserved_stock FROM product_variants WHERE id = $1",
			varID,
		).Scan(&currentStock, &reservedStock))
		assert.Equal(t, 5, currentStock)
		assert.Equal(t, 4, reservedStock)
		assert.GreaterOrEqual(t, currentStock, reservedStock)
	})

	// Subteste 2: múltiplos pedidos concorrentes disputando saldo de material sob_encomenda.
	t.Run("sob_encomenda material stock race prevents overselling", func(t *testing.T) {
		resp := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
			"category_id":      cat.Id.String(),
			"name":             "Bolo Sob Encomenda",
			"service_type":     "sob_encomenda",
			"active":           true,
			"available_online": true,
			"variants": []map[string]any{
				{"name": "Médio", "price_cents": 12000, "active": true},
			},
		})
		require.Equal(t, http.StatusCreated, resp.Code)
		var prod oapi.ProductResponse
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &prod))
		varID := uuid.UUID(prod.Variants[0].Id)

		// Farinha restante = 1500g; receita consome 400g/unidade -> apenas 3 pedidos de 1 unidade cabem (1200g <= 1500g).
		resp = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+varID.String(), env.adminToken, map[string]any{
			"yield_units": 1,
			"items":       []map[string]any{{"material_id": matID.String(), "quantity_milli": 400_000, "sort_order": 1}},
		})
		require.Equal(t, http.StatusOK, resp.Code)

		const workers = 10
		codes := make([]int, workers)
		bodies := make([]string, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(workers)

		for i := range workers {
			go func(idx int) {
				defer wg.Done()
				<-start
				r := doPublicOrderRequest(t, router, fmt.Sprintf("race-made-%02d-%s", idx, uuid.NewString()), map[string]any{
					"type":           "retirada",
					"customer_name":  fmt.Sprintf("Encomenda %d", idx),
					"customer_phone": "11999991111",
					"payment_method": "pix_online",
					"items":          []map[string]any{{"product_variant_id": varID.String(), "quantity": 1}},
				})
				codes[idx] = r.Code
				bodies[idx] = r.Body.String()
			}(i)
		}

		close(start)
		wg.Wait()

		var created, conflicts int
		for i := range workers {
			switch codes[i] {
			case http.StatusCreated:
				created++
			case http.StatusConflict:
				conflicts++
			default:
				t.Fatalf("unexpected status %d for worker %d: %s", codes[i], i, bodies[i])
			}
		}
		assert.Equal(t, 3, created)
		assert.Equal(t, 7, conflicts)

		var currentMilli, reservedMilli int64
		require.NoError(t, env.pool.QueryRow(ctx,
			"SELECT current_stock_milli, reserved_stock_milli FROM materials WHERE id = $1",
			matID,
		).Scan(&currentMilli, &reservedMilli))
		assert.Equal(t, int64(1_500_000), currentMilli)
		assert.Equal(t, int64(1_200_000), reservedMilli)
		assert.GreaterOrEqual(t, currentMilli, reservedMilli)
	})
}
