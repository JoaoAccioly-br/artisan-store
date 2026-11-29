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
	"github.com/joao-accioly/artisan-store/api/internal/payment"
	"github.com/joao-accioly/artisan-store/api/internal/platform/db"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/platform/storage"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/security"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

const phase6TestWebhookSecret = "phase6-e2e-webhook-secret-12345"

type phase6TestEnv struct {
	pool           *pgxpool.Pool
	router         http.Handler
	worker         *service.ReservationWorker
	adminToken     string
	atendenteToken string
	cozinhaToken   string
	driverAToken   string
	driverBToken   string
	driverAID      uuid.UUID
	driverBID      uuid.UUID
}

func setupPhase6TestEnv(t *testing.T) *phase6TestEnv {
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
		JWTAccessSecret:               "phase6-e2e-integration-jwt-secret-32c",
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
		PaymentProvider:               config.PaymentProviderFake,
		PixWebhookSecret:              phase6TestWebhookSecret,
		PixKey:                        "pix@doceria.com",
		PixMerchantName:               "Doceria Artesanal",
		PixMerchantCity:               "Sao Paulo",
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
	payProvider := payment.NewFakeProvider(payment.FakeProviderConfig{
		WebhookSecret: cfg.PixWebhookSecret,
		PixKey:        cfg.PixKey,
		MerchantName:  cfg.PixMerchantName,
		MerchantCity:  cfg.PixMerchantCity,
	})

	orderSvc, err := service.NewOrderService(pool, bridge, service.OrderServiceConfig{
		DefaultPixReservationTTL: cfg.PixReservationTTL,
		PaymentProvider:          payProvider,
	}, log)
	require.NoError(t, err)
	customerSvc, err := service.NewCustomerService(pool, log)
	require.NoError(t, err)
	deliverySvc, err := service.NewDeliveryService(pool, bridge, log)
	require.NoError(t, err)
	paymentSvc, err := service.NewPaymentService(pool, payProvider, bridge, log)
	require.NoError(t, err)
	reportSvc, err := service.NewReportService(pool, log)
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
		Customers:            customerSvc,
		Deliveries:           deliverySvc,
		Payments:             paymentSvc,
		Reports:              reportSvc,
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

	createUser := func(name, email, role string) uuid.UUID {
		rec := doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/users", adminToken, map[string]string{
			"name":     name,
			"email":    email,
			"password": "UserPassword#123",
			"role":     role,
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var u oapi.UserResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &u))
		return uuid.UUID(u.Id)
	}

	createUser("Atendente Loja", "atendente@doceria.com", "atendente")
	createUser("Cozinha Loja", "cozinha@doceria.com", "cozinha")
	driverAID := createUser("Entregador A", "drivera@doceria.com", "entregador")
	driverBID := createUser("Entregador B", "driverb@doceria.com", "entregador")

	return &phase6TestEnv{
		pool:           pool,
		router:         router,
		worker:         worker,
		adminToken:     adminToken,
		atendenteToken: loginUser("atendente@doceria.com", "UserPassword#123"),
		cozinhaToken:   loginUser("cozinha@doceria.com", "UserPassword#123"),
		driverAToken:   loginUser("drivera@doceria.com", "UserPassword#123"),
		driverBToken:   loginUser("driverb@doceria.com", "UserPassword#123"),
		driverAID:      driverAID,
		driverBID:      driverBID,
	}
}

func doPixWebhookRequest(t *testing.T, router http.Handler, signature string, rawBody []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/payments/pix/webhook", bytes.NewReader(rawBody))
	req.Header.Set("Content-Type", "application/json")
	if signature != "" {
		req.Header.Set(payment.WebhookSignatureHeader, signature)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPhase6EndToEnd_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	env := setupPhase6TestEnv(t)
	router := env.router

	// Inicia SSE para validar order.updated emitido por webhook Pix e entrega.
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

	// Abre loja e configura catálogo base (material Chocolate + produto pronta_entrega + receita + lote).
	rec := doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/settings", env.adminToken, map[string]any{
		"manual_status":               "open",
		"allow_scheduling":            true,
		"pix_reservation_ttl_minutes": 15,
		"accepted_payment_methods":    []string{"pix_online", "cartao_entrega", "dinheiro_entrega", "pagamento_retirada"},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/categories", env.adminToken, map[string]any{"name": "Doces Finos"})
	require.Equal(t, http.StatusCreated, rec.Code)
	var cat oapi.CategoryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cat))

	// Material: 5000g por R$ 500,00 -> avg cost = 10 centavos/g.
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/materials", env.adminToken, map[string]any{
		"name":                     "Chocolate Importado",
		"unit":                     "g",
		"initial_stock_milli":      5_000_000,
		"initial_total_cost_cents": 50000,
		"min_stock_milli":          500_000,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var mat oapi.MaterialResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &mat))
	matID := uuid.UUID(mat.Id)

	// Produto pronta_entrega: Trufa (preço 4000c, custo inicial = 100g * 10c = 1000c -> margem 3000c = 75.00%).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/products", env.adminToken, map[string]any{
		"category_id":      cat.Id.String(),
		"name":             "Trufa Artesanal",
		"service_type":     "pronta_entrega",
		"active":           true,
		"available_online": true,
		"variants": []map[string]any{
			{"name": "Caixa 4", "price_cents": 4000, "min_stock": 2, "active": true},
		},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var prod oapi.ProductResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &prod))
	varID := uuid.UUID(prod.Variants[0].Id)

	rec = doJSONRequest(t, router, http.MethodPut, "/api/v1/admin/recipes/"+varID.String(), env.adminToken, map[string]any{
		"yield_units": 1,
		"items":       []map[string]any{{"material_id": matID.String(), "quantity_milli": 100_000, "sort_order": 1}},
	})
	require.Equal(t, http.StatusOK, rec.Code)

	// Produz 20 unidades (consome 2000g -> restam 3000g).
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/production/batches", env.cozinhaToken, map[string]any{
		"product_variant_id": varID.String(),
		"quantity_produced":  20,
	})
	require.Equal(t, http.StatusCreated, rec.Code)

	// =========================================================================
	// 1) Delivery Zones CRUD + Overlapping CEP Specificity + Neighborhood Fallback
	// =========================================================================
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/delivery-zones", env.adminToken, map[string]any{
		"neighborhood":      "Região Central",
		"cep_start":         "01000-000",
		"cep_end":           "01999-999",
		"fee_cents":         1500,
		"estimated_minutes": 45,
		"active":            true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var broadZone oapi.DeliveryZoneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &broadZone))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/delivery-zones", env.adminToken, map[string]any{
		"neighborhood":      "Centro Histórico",
		"cep_start":         "01001-000",
		"cep_end":           "01002-999",
		"fee_cents":         600,
		"estimated_minutes": 25,
		"active":            true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var narrowZone oapi.DeliveryZoneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &narrowZone))

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/delivery-zones", env.adminToken, map[string]any{
		"neighborhood":      "Vila Mariana",
		"fee_cents":         900,
		"estimated_minutes": 35,
		"active":            true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/delivery-zones", env.adminToken, map[string]any{
		"neighborhood":      "Zona Temporária",
		"cep_start":         "09000-000",
		"cep_end":           "09000-999",
		"fee_cents":         500,
		"estimated_minutes": 20,
		"active":            true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var tempZone oapi.DeliveryZoneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tempZone))

	// Update + Delete zona sem entregas vinculadas
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/delivery-zones/"+tempZone.Id.String(), env.adminToken, map[string]any{
		"fee_cents": 550,
		"active":    false,
	})
	require.Equal(t, http.StatusOK, rec.Code)
	rec = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/delivery-zones/"+tempZone.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Cotação por CEP sobreposto -> zona mais específica vence (600c / 25m)
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/public/delivery/quote", "", map[string]any{
		"zip_code": "01001-500",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var quoteCEP oapi.DeliveryQuoteResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &quoteCEP))
	assert.Equal(t, narrowZone.Id, quoteCEP.ZoneId)
	assert.Equal(t, int64(600), quoteCEP.FeeCents)
	assert.Equal(t, 25, quoteCEP.EstimatedMinutes)

	// Cotação com CEP fora de faixa cai no fallback por bairro (case-insensitive)
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/public/delivery/quote", "", map[string]any{
		"zip_code":     "04101-000",
		"neighborhood": "  vila mariana ",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var quoteNeigh oapi.DeliveryQuoteResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &quoteNeigh))
	assert.Equal(t, int64(900), quoteNeigh.FeeCents)

	// Pedido público fora da cobertura -> 409 DELIVERY_ZONE_NOT_COVERED
	rec = doPublicOrderRequest(t, router, "idem-out-of-zone-001", map[string]any{
		"type":           "entrega",
		"customer_name":  "Fora Area",
		"customer_phone": "11911112222",
		"payment_method": "pix_online",
		"delivery_address": map[string]any{
			"street": "Rua Longe", "number": "99", "neighborhood": "Extremo Sul", "city": "SP", "state": "SP", "zip_code": "09999-000",
		},
		"items": []map[string]any{{"product_variant_id": varID.String(), "quantity": 1}},
	})
	assert.Equal(t, http.StatusConflict, rec.Code)
	var zoneErr oapi.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &zoneErr))
	require.NotNil(t, zoneErr.Error.Details)
	assert.Equal(t, "DELIVERY_ZONE_NOT_COVERED", (*zoneErr.Error.Details)["reason"])

	// =========================================================================
	// 2) Full Pix Lifecycle: Charge -> Invalid HMAC -> Valid Webhook -> Replay -> Concurrent -> Late Webhook
	// =========================================================================
	rec = doPublicOrderRequest(t, router, "idem-pix-flow-001", map[string]any{
		"type":           "entrega",
		"customer_name":  "Juliana Pix",
		"customer_phone": "(11) 98888-1111",
		"customer_email": "juliana@example.com",
		"payment_method": "pix_online",
		"delivery_address": map[string]any{
			"street": "Rua Direita", "number": "50", "neighborhood": "Centro", "city": "São Paulo", "state": "SP", "zip_code": "01001-200",
		},
		"items": []map[string]any{{"product_variant_id": varID.String(), "quantity": 2}}, // 2*4000 + 600 frete = 8600
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var pixOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &pixOrder))
	assert.Equal(t, int64(600), pixOrder.DeliveryFeeCents)
	assert.Equal(t, int64(8600), pixOrder.TotalCents)
	require.NotNil(t, pixOrder.Payment)
	require.NotNil(t, pixOrder.Delivery)
	assert.Equal(t, oapi.DeliveryStatusPendente, pixOrder.Delivery.Status)
	require.NotEmpty(t, pixOrder.Payment.Txid)
	assert.Contains(t, pixOrder.Payment.QrCodePayload, "br.gov.bcb.pix")

	pixPayloadBytes := []byte(fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":%d,"external_ref":"gw_p6_1"}`, *pixOrder.Payment.Txid, pixOrder.TotalCents))

	// Invalid HMAC rejected with 401
	rec = doPixWebhookRequest(t, router, "sha256=deadbeef", pixPayloadBytes)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Tampered body with signature of original payload rejected with 401
	validSig := payment.SignWebhookBody(phase6TestWebhookSecret, pixPayloadBytes)
	rec = doPixWebhookRequest(t, router, validSig, []byte(fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":8600, "tampered":true}`, *pixOrder.Payment.Txid)))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Valid HMAC webhook confirms order, commits stock (20 -> 18, reserved 0), emits SSE order.updated
	rec = doPixWebhookRequest(t, router, validSig, pixPayloadBytes)
	require.Equal(t, http.StatusOK, rec.Code)
	var whResp oapi.PixWebhookAckResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &whResp))
	assert.True(t, whResp.Received)
	assert.Equal(t, "confirmed", whResp.Status)

	var curStock, resStock int
	require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock, reserved_stock FROM product_variants WHERE id = $1", varID).Scan(&curStock, &resStock))
	assert.Equal(t, 18, curStock)
	assert.Equal(t, 0, resStock)

	// Duplicate webhook replay -> 200 already_paid, sem duplicar baixa
	rec = doPixWebhookRequest(t, router, validSig, pixPayloadBytes)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &whResp))
	assert.Equal(t, "already_paid", whResp.Status)
	require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock FROM product_variants WHERE id = $1", varID).Scan(&curStock))
	assert.Equal(t, 18, curStock)

	// Verifica evento SSE order.updated com status confirmado
	seenConfirmedSSE := false
	deadline := time.After(3 * time.Second)
	for !seenConfirmedSSE {
		select {
		case ev := <-sseEventsCh:
			if ev.Type == "order.updated" && strings.Contains(ev.Data, pixOrder.Id.String()) && strings.Contains(ev.Data, `"confirmado"`) {
				seenConfirmedSSE = true
			}
		case <-deadline:
			t.Fatal("timed out waiting for SSE order.updated on Pix webhook confirmation")
		}
	}

	// Concurrent duplicate webhooks for a fresh Pix order -> no double-commit stock
	rec = doPublicOrderRequest(t, router, "idem-pix-conc-001", map[string]any{
		"type":           "retirada",
		"customer_name":  "Concorrente Pix",
		"customer_phone": "11977771111",
		"payment_method": "pix_online",
		"items":          []map[string]any{{"product_variant_id": varID.String(), "quantity": 3}},
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var concOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &concOrder))
	require.NotNil(t, concOrder.Payment)
	require.NotNil(t, concOrder.Payment.Txid)

	concBody := []byte(fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":%d}`, *concOrder.Payment.Txid, concOrder.TotalCents))
	concSig := payment.SignWebhookBody(phase6TestWebhookSecret, concBody)

	const concWorkers = 8
	concResults := make([]string, concWorkers)
	startCh := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(concWorkers)
	for i := range concWorkers {
		go func(idx int) {
			defer wg.Done()
			<-startCh
			r := doPixWebhookRequest(t, router, concSig, concBody)
			require.Equal(t, http.StatusOK, r.Code)
			var resp oapi.PixWebhookAckResponse
			require.NoError(t, json.Unmarshal(r.Body.Bytes(), &resp))
			concResults[idx] = resp.Status
		}(i)
	}
	close(startCh)
	wg.Wait()

	confirmedCount, replayCount := 0, 0
	for _, st := range concResults {
		switch st {
		case "confirmed":
			confirmedCount++
		case "already_paid":
			replayCount++
		default:
			t.Fatalf("unexpected concurrent webhook status %q", st)
		}
	}
	assert.Equal(t, 1, confirmedCount)
	assert.Equal(t, concWorkers-1, replayCount)
	require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock, reserved_stock FROM product_variants WHERE id = $1", varID).Scan(&curStock, &resStock))
	assert.Equal(t, 15, curStock) // 18 - 3 = 15 (deduzido exatamente 1x!)
	assert.Equal(t, 0, resStock)

	// Late webhook after ReservationWorker expiration -> does NOT revive cancelled order, fails delivery, or corrupt stock
	rec = doPublicOrderRequest(t, router, "idem-pix-expired-001", map[string]any{
		"type":           "entrega",
		"customer_name":  "Expirado Pix",
		"customer_phone": "11966661111",
		"payment_method": "pix_online",
		"delivery_address": map[string]any{
			"street": "Rua Expirada", "number": "10", "neighborhood": "Centro", "city": "São Paulo", "state": "SP", "zip_code": "01001-200",
		},
		"items": []map[string]any{{"product_variant_id": varID.String(), "quantity": 2}}, // 2*4000 + 600 frete = 8600
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var expOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &expOrder))
	require.NotNil(t, expOrder.Payment)
	require.NotNil(t, expOrder.Payment.Txid)
	require.NotNil(t, expOrder.Delivery)

	_, err = env.pool.Exec(ctx, "UPDATE orders SET reservation_expires_at = NOW() - INTERVAL '5 minutes' WHERE id = $1", uuid.UUID(expOrder.Id))
	require.NoError(t, err)
	expCount, err := env.worker.ProcessExpiredOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, expCount)

	// Verifica que a entrega vinculada foi marcada como falhou automaticamente
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/deliveries/"+expOrder.Delivery.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var expDelivery oapi.DeliveryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &expDelivery))
	assert.Equal(t, oapi.DeliveryStatusFalhou, expDelivery.Status)
	assert.Equal(t, "Reserva Pix expirada automaticamente", expDelivery.FailureReason)

	lateBody := []byte(fmt.Sprintf(`{"txid":%q,"status":"paid","amount_cents":%d}`, *expOrder.Payment.Txid, expOrder.TotalCents))
	lateSig := payment.SignWebhookBody(phase6TestWebhookSecret, lateBody)
	rec = doPixWebhookRequest(t, router, lateSig, lateBody)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &whResp))
	assert.Equal(t, "late_payment_rejected", whResp.Status)

	// Order permanece cancelado, stock permanece 15/0, pagamento estornado
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+expOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var gotExpOrd oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &gotExpOrd))
	assert.Equal(t, oapi.OrderStatusCancelado, gotExpOrd.Status)

	require.NoError(t, env.pool.QueryRow(ctx, "SELECT current_stock, reserved_stock FROM product_variants WHERE id = $1", varID).Scan(&curStock, &resStock))
	assert.Equal(t, 15, curStock)
	assert.Equal(t, 0, resStock)

	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+expOrder.Id.String()+"/payments", env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var expPayList struct {
		Data []oapi.PaymentResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &expPayList))
	require.Len(t, expPayList.Data, 1)
	assert.Equal(t, oapi.PaymentRecordStatusEstornado, expPayList.Data[0].Status)

	// Concurrent public customer creation com mesmo telefone e e-mail -> zero 500s e exatamente 1 cliente ativo
	const custConc = 6
	custStatuses := make([]int, custConc)
	custStart := make(chan struct{})
	var custWG sync.WaitGroup
	custWG.Add(custConc)
	for i := range custConc {
		go func(idx int) {
			defer custWG.Done()
			<-custStart
			r := doPublicOrderRequest(t, router, fmt.Sprintf("idem-cust-conc-%02d-%s", idx, uuid.NewString()), map[string]any{
				"type":           "retirada",
				"customer_name":  "Cliente Concorrente",
				"customer_phone": "(11) 93333-4444",
				"customer_email": "concorrente@example.com",
				"payment_method": "pagamento_retirada",
				"items":          []map[string]any{{"product_variant_id": varID.String(), "quantity": 1}},
			})
			custStatuses[idx] = r.Code
		}(i)
	}
	close(custStart)
	custWG.Wait()
	for idx, code := range custStatuses {
		assert.Equal(t, http.StatusCreated, code, "worker %d returned unexpected status", idx)
	}
	var custCount int
	require.NoError(t, env.pool.QueryRow(ctx, "SELECT COUNT(*) FROM customers WHERE LOWER(email) = 'concorrente@example.com' AND anonymized_at IS NULL").Scan(&custCount))
	assert.Equal(t, 1, custCount)

	// =========================================================================
	// 3) Delivery Lifecycle + Driver RBAC Isolation + Failure + Re-dispatch
	// =========================================================================
	// Cria pedido delivery em dinheiro para validar baixa automática do pagamento na entrega.
	rec = doPublicOrderRequest(t, router, "idem-cash-deliv-001", map[string]any{
		"type":             "entrega",
		"customer_name":    "Rafael Entrega",
		"customer_phone":   "(11) 95555-4444",
		"payment_method":   "dinheiro_entrega",
		"change_for_cents": 10000,
		"delivery_address": map[string]any{
			"street": "Rua XV", "number": "200", "neighborhood": "Centro", "city": "São Paulo", "state": "SP", "zip_code": "01001-300",
		},
		"items": []map[string]any{{"product_variant_id": varID.String(), "quantity": 1}}, // 4000 + 600 = 4600
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var cashDelOrder oapi.PublicOrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cashDelOrder))
	require.NotNil(t, cashDelOrder.Delivery)
	delID := cashDelOrder.Delivery.Id

	// Avança pedido para confirmado -> em_preparo -> pronto
	for _, st := range []struct {
		token  string
		status string
	}{
		{token: env.atendenteToken, status: "confirmado"},
		{token: env.cozinhaToken, status: "em_preparo"},
		{token: env.cozinhaToken, status: "pronto"},
	} {
		r := doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/orders/"+cashDelOrder.Id.String()+"/status", st.token, map[string]any{
			"status": st.status,
		})
		require.Equal(t, http.StatusOK, r.Code)
	}

	// Atribui Driver A
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/deliveries/"+delID.String()+"/assign", env.atendenteToken, map[string]any{
		"driver_id": env.driverAID.String(),
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var delAssigned oapi.DeliveryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &delAssigned))
	assert.Equal(t, oapi.DeliveryStatusAtribuida, delAssigned.Status)

	// Driver B NÃO pode visualizar ou atualizar entrega de Driver A -> 403
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/deliveries/"+delID.String(), env.driverBToken, nil)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/deliveries/"+delID.String()+"/status", env.driverBToken, map[string]any{
		"status": "em_rota",
	})
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Driver B listagem não inclui entrega atribuída a Driver A (inclui apenas unassigned + próprias)
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/deliveries", env.driverBToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var driverBList struct {
		Data []oapi.DeliveryResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &driverBList))
	for _, d := range driverBList.Data {
		assert.NotEqual(t, delID, d.Id)
	}

	// Driver A inicia rota -> pedido sincroniza para saiu_para_entrega
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/deliveries/"+delID.String()+"/status", env.driverAToken, map[string]any{
		"status": "em_rota",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+cashDelOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var ordOut oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ordOut))
	assert.Equal(t, oapi.OrderStatusSaiuParaEntrega, ordOut.Status)

	// Driver A registra falha -> reatribuição para Driver B -> em_rota -> entregue
	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/deliveries/"+delID.String()+"/status", env.driverAToken, map[string]any{
		"status":         "falhou",
		"failure_reason": "Portaria fechada",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/deliveries/"+delID.String()+"/assign", env.atendenteToken, map[string]any{
		"driver_id": env.driverBID.String(),
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/deliveries/"+delID.String()+"/status", env.driverBToken, map[string]any{
		"status": "em_rota",
	})
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/deliveries/"+delID.String()+"/status", env.driverBToken, map[string]any{
		"status": "entregue",
	})
	require.Equal(t, http.StatusOK, rec.Code)
	var delDone oapi.DeliveryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &delDone))
	assert.Equal(t, oapi.DeliveryStatusEntregue, delDone.Status)
	assert.NotNil(t, delDone.DeliveredAt)

	// Pedido vinculado sincronizado para entregue + pagamento dinheiro marcado pago
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+cashDelOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var ordDelivered oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ordDelivered))
	assert.Equal(t, oapi.OrderStatusEntregue, ordDelivered.Status)
	assert.Equal(t, oapi.PaymentStatusPago, ordDelivered.PaymentStatus)
	require.NotNil(t, ordDelivered.Payment)
	assert.Equal(t, oapi.PaymentRecordStatusPago, ordDelivered.Payment.Status)

	// =========================================================================
	// 4) Customers & Addresses CRUD (single is_default) + Order History + LGPD Anonymize
	// =========================================================================
	// Localiza cliente auto-vinculado pelo pedido de Juliana Pix
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/customers?search=juliana", env.atendenteToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var custList struct {
		Data []oapi.CustomerResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &custList))
	require.Len(t, custList.Data, 1)
	julianaID := custList.Data[0].Id

	// Adiciona 2 endereços default -> apenas o último permanece is_default=true
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/customers/"+julianaID.String()+"/addresses", env.atendenteToken, map[string]any{
		"street": "Rua 1", "number": "10", "neighborhood": "Centro", "city": "São Paulo", "state": "sp", "zip_code": "01001-000", "is_default": true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var addr1 oapi.CustomerAddressResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &addr1))
	assert.True(t, addr1.IsDefault)

	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/customers/"+julianaID.String()+"/addresses", env.atendenteToken, map[string]any{
		"street": "Rua 2", "number": "20", "neighborhood": "Vila Mariana", "city": "São Paulo", "state": "sp", "zip_code": "04101-000", "is_default": true,
	})
	require.Equal(t, http.StatusCreated, rec.Code)
	var addr2 oapi.CustomerAddressResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &addr2))
	assert.True(t, addr2.IsDefault)

	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/customers/"+julianaID.String()+"/addresses", env.atendenteToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var addrList struct {
		Data []oapi.CustomerAddressResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &addrList))
	require.Len(t, addrList.Data, 2)
	defaultCount := 0
	for _, a := range addrList.Data {
		if a.IsDefault {
			defaultCount++
			assert.Equal(t, addr2.Id, a.Id)
		}
	}
	assert.Equal(t, 1, defaultCount)

	// Histórico de pedidos do cliente contém pixOrder
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/customers/"+julianaID.String()+"/orders", env.atendenteToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var custOrders oapi.PaginatedOrdersResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &custOrders))
	require.Len(t, custOrders.Data, 1)
	assert.Equal(t, pixOrder.Id, custOrders.Data[0].Id)

	// =========================================================================
	// 5) Reports Verification BEFORE & AFTER Material Cost Change + LGPD Anonymization
	// =========================================================================
	// Altera custo médio do material Chocolate via nova compra (entrada_compra) após os pedidos terem sido feitos:
	// Estoque atual = 3000g @ 10c/g (30000c). Compra +3000g por 90000c (30c/g) -> novo avg = 20c/g.
	// Margem histórica dos pedidos anteriores DEVE permanecer baseada no snapshot (1000c/un), nunca 2000c/un!
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/stock/movements", env.adminToken, map[string]any{
		"target_type":      "material",
		"target_id":        matID.String(),
		"movement_type":    "entrada_compra",
		"quantity":         3_000_000,
		"unit":             "g",
		"total_cost_cents": 90000,
		"reason":           "Alta do cacau",
	})
	require.Equal(t, http.StatusCreated, rec.Code)

	// Anonimiza Juliana (LGPD) -> scrub PII mantendo bairro/cidade/UF/CEP e valores financeiros intactos
	rec = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/customers/"+julianaID.String()+"/anonymize", env.adminToken, map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code)
	var anonCust oapi.CustomerResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &anonCust))
	assert.Equal(t, "Cliente Anonimizado", anonCust.Name)
	assert.Empty(t, anonCust.Phone)
	assert.Empty(t, anonCust.Email)

	// Endereços removidos e PII no pedido anonimizada preservando bairro/CEP
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/orders/"+pixOrder.Id.String(), env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var scrubbedOrd oapi.OrderResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &scrubbedOrd))
	assert.Equal(t, "Cliente Anonimizado", scrubbedOrd.CustomerName)
	assert.Empty(t, scrubbedOrd.CustomerPhone)
	require.NotNil(t, scrubbedOrd.DeliveryAddress)
	assert.Equal(t, "Anonimizado", scrubbedOrd.DeliveryAddress.Street)
	assert.Equal(t, "Centro", scrubbedOrd.DeliveryAddress.Neighborhood)
	assert.Equal(t, "01001-200", scrubbedOrd.DeliveryAddress.ZipCode)

	// Pedidos válidos no período:
	// 1) pixOrder: 2 un * 4000 + 600 frete = 8600 (cost = 2000)
	// 2) concOrder: 3 un * 4000 = 12000 (cost = 3000)
	// 3) 6x custConc: 6 un * 4000 = 24000 (cost = 6000)
	// 4) cashDelOrder: 1 un * 4000 + 600 frete = 4600 (cost = 1000)
	// Total não cancelado = 49200 (9 pedidos, avg = 5466); cancelado = expOrder (2 un * 4000 + 600 frete = 8600, count = 1)
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reports/sales?granularity=day", env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var salesRep oapi.SalesReportResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &salesRep))
	assert.Equal(t, int64(9), salesRep.OrderCount)
	assert.Equal(t, int64(49200), salesRep.TotalRevenueCents)
	assert.Equal(t, int64(48000), salesRep.SubtotalCents)
	assert.Equal(t, int64(1200), salesRep.DeliveryFeeCents)
	assert.Equal(t, int64(5466), salesRep.AvgTicketCents)
	assert.Equal(t, int64(1), salesRep.CancelledCount)
	assert.Equal(t, int64(8600), salesRep.CancelledTotalCents)

	// Top products: 12 unidades (2+3+6+1), 9 pedidos, receita de itens 48000
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reports/top-products?limit=5", env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var topRep oapi.TopProductsReportResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &topRep))
	require.Len(t, topRep.Items, 1)
	assert.Equal(t, int64(12), topRep.Items[0].QuantitySold)
	assert.Equal(t, int64(9), topRep.Items[0].OrderCount)
	assert.Equal(t, int64(48000), topRep.Items[0].RevenueCents)

	// Margins report: revenue=48000, cost=12000 (snapshot preservado mesmo após alta do cacau!), profit=36000, 7500 bps ("75.00")
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reports/margins", env.adminToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var marginsRep oapi.MarginsReportResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &marginsRep))
	assert.Equal(t, int64(48000), marginsRep.RevenueCents)
	assert.Equal(t, int64(12000), marginsRep.CostCents)
	assert.Equal(t, int64(36000), marginsRep.GrossProfitCents)
	assert.Equal(t, int64(7500), marginsRep.MarginBps)
	assert.Equal(t, "75.00", marginsRep.MarginPercent)

	// Stock report (cozinha também tem acesso)
	rec = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reports/stock", env.cozinhaToken, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var stockRep oapi.StockReportResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &stockRep))
	assert.Equal(t, 1, stockRep.TotalActiveMaterials)
	// 6000g * 20c/g = 120000c
	assert.Equal(t, int64(120000), stockRep.TotalMaterialValuationCents)
	assert.Equal(t, int64(140000), stockRep.PurchaseSpendCents)
	assert.Equal(t, int64(1), stockRep.ProductionBatchesCount)
	assert.Equal(t, int64(20), stockRep.ProductionUnitsProduced)
	require.Len(t, stockRep.Variants, 1)
	assert.Equal(t, 14, stockRep.Variants[0].CurrentStock) // 20 - 2 - 3 - 1 = 14 (6 custConc ainda em 'novo' -> reserved=6)
	assert.Equal(t, 6, stockRep.Variants[0].ReservedStock)
}
