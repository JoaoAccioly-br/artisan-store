package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
)

// newAuthedTestClient cria um SessionClient apontando para srv com tokens pré-carregados no keyring em memória.
func newAuthedTestClient(t *testing.T, srv *httptest.Server, tokens keyring.Tokens, opts ...SessionClientOption) (*SessionClient, *keyring.MemoryStore) {
	t.Helper()

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}
	if err := store.SaveTokens(tokens); err != nil {
		t.Fatalf("SaveTokens error: %v", err)
	}
	client, err := NewSessionClient(store, opts...)
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}
	return client, store
}

func apiErrorBody(code, message string) map[string]any {
	return map[string]any{"error": map[string]any{"code": code, "message": message}}
}

// parseMultipartFile lê o corpo multipart da requisição e devolve o campo/arquivo único enviado.
func parseMultipartFile(t *testing.T, r *http.Request) (field, filename string, content []byte) {
	t.Helper()

	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("parse Content-Type %q: %v", r.Header.Get("Content-Type"), err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("got media type %q, want multipart/form-data", mediaType)
	}
	boundary := params["boundary"]
	if boundary == "" {
		t.Fatal("expected multipart boundary parameter in Content-Type")
	}

	reader := multipart.NewReader(r.Body, boundary)
	part, err := reader.NextPart()
	if err != nil {
		t.Fatalf("read first multipart part: %v", err)
	}
	content, err = io.ReadAll(part)
	if err != nil {
		t.Fatalf("read multipart part bytes: %v", err)
	}
	if _, nextErr := reader.NextPart(); !errors.Is(nextErr, io.EOF) {
		t.Fatalf("expected exactly one multipart part, next error = %v", nextErr)
	}
	return part.FormName(), part.FileName(), content
}

func TestSessionClient_UploadProductImage_MultipartAndFilenameSanitizing(t *testing.T) {
	productID := uuid.New()
	// Bytes binários (inclui NUL, CRLF e sequência parecida com boundary) devem chegar intactos.
	imageBytes := []byte("\x89PNG\r\n\x1a\n\x00\x01\x02--fake-boundary--\r\n\xff\xfe")

	var gotField, gotFilename, gotAuth string
	var gotContent []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/admin/products/"+productID.String()+"/image" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		gotField, gotFilename, gotContent = parseMultipartFile(t, r)
		writeJSON(t, w, http.StatusOK, map[string]any{"id": productID.String(), "name": "Bolo", "image_url": "/media/bolo.png"})
	}))
	defer srv.Close()

	client, _ := newAuthedTestClient(t, srv, keyring.Tokens{AccessToken: "tok", RefreshToken: "rt"})

	// Tentativa de path traversal no nome do arquivo deve ser reduzida ao basename.
	product, err := client.UploadProductImage(context.Background(), productID, "../../etc/bolo.png", imageBytes)
	if err != nil {
		t.Fatalf("UploadProductImage() error: %v", err)
	}
	if product.Id != productID {
		t.Fatalf("got product id %s, want %s", product.Id, productID)
	}
	if gotAuth != "Bearer tok" {
		t.Fatalf("got Authorization %q, want Bearer tok", gotAuth)
	}
	// O contrato OpenAPI (AdminUploadProductImageMultipartBody.File) define o campo como "file".
	if gotField != "file" {
		t.Fatalf("got multipart field %q, want %q", gotField, "file")
	}
	if gotFilename != "bolo.png" {
		t.Fatalf("got filename %q, want bolo.png (basename only)", gotFilename)
	}
	if !bytes.Equal(gotContent, imageBytes) {
		t.Fatalf("multipart bytes mismatch: got %q, want %q", gotContent, imageBytes)
	}

	// Nome vazio cai no default image.png.
	if _, err := client.UploadProductImage(context.Background(), productID, "   ", imageBytes); err != nil {
		t.Fatalf("UploadProductImage() with blank filename error: %v", err)
	}
	if gotFilename != "image.png" {
		t.Fatalf("got default filename %q, want image.png", gotFilename)
	}

	// Imagem vazia é rejeitada localmente sem chamar a API.
	if _, err := client.UploadProductImage(context.Background(), productID, "x.png", nil); err == nil {
		t.Fatal("expected error for empty image bytes")
	}
}

func TestSessionClient_UploadProductImage_401RefreshRetryKeepsBodyIntact(t *testing.T) {
	productID := uuid.New()
	imageBytes := bytes.Repeat([]byte{0xDE, 0xAD, 0xBE, 0xEF, 0x00, '\r', '\n'}, 4096) // ~28KB

	var uploadCalls, refreshCalls atomic.Int32
	var bodiesOK atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/products/" + productID.String() + "/image":
			uploadCalls.Add(1)
			// Sempre lê e valida o corpo completo, inclusive na primeira tentativa que receberá 401.
			field, filename, content := parseMultipartFile(t, r)
			if field == "file" && filename == "foto.webp" && bytes.Equal(content, imageBytes) {
				bodiesOK.Add(1)
			}
			if r.Header.Get("Authorization") != "Bearer fresh-access" {
				writeJSON(t, w, http.StatusUnauthorized, apiErrorBody("TOKEN_EXPIRED", "Access token expirado"))
				return
			}
			writeJSON(t, w, http.StatusOK, map[string]any{"id": productID.String(), "name": "Torta"})

		case "/api/v1/admin/auth/refresh":
			refreshCalls.Add(1)
			var req RefreshTokenRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken != "old-refresh" {
				writeJSON(t, w, http.StatusUnauthorized, apiErrorBody("REFRESH_REVOKED", "inválido"))
				return
			}
			writeJSON(t, w, http.StatusOK, RefreshTokenResponse{
				AccessToken:  "fresh-access",
				RefreshToken: "fresh-refresh",
				TokenType:    "Bearer",
				ExpiresIn:    900,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, store := newAuthedTestClient(t, srv, keyring.Tokens{AccessToken: "expired-access", RefreshToken: "old-refresh"})

	product, err := client.UploadProductImage(context.Background(), productID, "foto.webp", imageBytes)
	if err != nil {
		t.Fatalf("UploadProductImage() error after 401 refresh: %v", err)
	}
	if product.Name != "Torta" {
		t.Fatalf("got product name %q, want Torta", product.Name)
	}
	if got := uploadCalls.Load(); got != 2 {
		t.Fatalf("expected 2 upload attempts (401 + retry), got %d", got)
	}
	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 refresh call, got %d", got)
	}
	if got := bodiesOK.Load(); got != 2 {
		t.Fatalf("expected intact multipart body (field+filename+bytes) on both attempts, got %d/2", got)
	}

	tokens, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() error: %v", err)
	}
	if tokens.AccessToken != "fresh-access" || tokens.RefreshToken != "fresh-refresh" {
		t.Fatalf("expected rotated tokens persisted, got %+v", tokens)
	}
}

func TestSessionClient_UploadProductImage_RefreshFailureAbortsWithoutRetry(t *testing.T) {
	productID := uuid.New()
	var uploadCalls atomic.Int32
	var expired atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/products/" + productID.String() + "/image":
			uploadCalls.Add(1)
			_, _ = io.Copy(io.Discard, r.Body)
			writeJSON(t, w, http.StatusUnauthorized, apiErrorBody("TOKEN_EXPIRED", "expirado"))
		case "/api/v1/admin/auth/refresh":
			writeJSON(t, w, http.StatusUnauthorized, apiErrorBody("REFRESH_TOKEN_EXPIRED", "Sessão expirada"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, store := newAuthedTestClient(t, srv,
		keyring.Tokens{AccessToken: "a", RefreshToken: "r"},
		WithOnSessionExpired(func() { expired.Add(1) }),
	)

	_, err := client.UploadProductImage(context.Background(), productID, "x.png", []byte("img"))
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "REFRESH_TOKEN_EXPIRED" {
		t.Fatalf("expected REFRESH_TOKEN_EXPIRED APIError, got %v", err)
	}
	if uploadCalls.Load() != 1 {
		t.Fatalf("expected a single upload attempt when refresh fails, got %d", uploadCalls.Load())
	}
	if expired.Load() != 1 {
		t.Fatalf("expected onSessionExpired once, got %d", expired.Load())
	}
	if tokens, _ := store.GetTokens(); !tokens.IsEmpty() {
		t.Fatalf("expected cleared tokens, got %+v", tokens)
	}
}

func TestSessionClient_UploadProductImage_ServerRejectionReturnsStructuredError(t *testing.T) {
	productID := uuid.New()
	var refreshCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/admin/auth/refresh" {
			refreshCalls.Add(1)
		}
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(t, w, http.StatusUnprocessableEntity, apiErrorBody("INVALID_IMAGE", "Formato de imagem não suportado"))
	}))
	defer srv.Close()

	client, _ := newAuthedTestClient(t, srv, keyring.Tokens{AccessToken: "a", RefreshToken: "r"})
	_, err := client.UploadProductImage(context.Background(), productID, "x.gif", []byte("GIF89a"))

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T (%v)", err, err)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity || apiErr.Code != "INVALID_IMAGE" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	if refreshCalls.Load() != 0 {
		t.Fatalf("non-401 errors must not trigger token refresh, got %d refresh calls", refreshCalls.Load())
	}
}

// recordedRequest guarda os dados relevantes de uma requisição recebida pelo servidor de teste.
type recordedRequest struct {
	Method string
	Path   string
	Query  string
	Auth   string
	Body   map[string]any
}

func TestSessionClient_7BMethods_RequestShapeAndDecoding(t *testing.T) {
	deliveryID := uuid.New()
	driverID := uuid.New()
	customerID := uuid.New()
	variantID := uuid.New()
	materialID := uuid.New()
	userID := uuid.New()

	var last recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = recordedRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.RawQuery,
			Auth:   r.Header.Get("Authorization"),
		}
		last.Body = nil
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if err := json.Unmarshal(raw, &last.Body); err != nil {
				t.Errorf("decode request body for %s %s: %v", r.Method, r.URL.Path, err)
			}
		}

		switch {
		case r.URL.Path == "/api/v1/admin/deliveries":
			writeJSON(t, w, http.StatusOK, map[string]any{
				"data": []map[string]any{{"id": deliveryID.String(), "status": "pendente", "fee_cents": 800, "change_for_cents": 10000}},
				"meta": map[string]any{"page": 1, "page_size": 20, "total_items": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/admin/deliveries/"+deliveryID.String()+"/assign":
			writeJSON(t, w, http.StatusOK, map[string]any{"id": deliveryID.String(), "status": "atribuida", "driver_id": driverID.String()})
		case r.URL.Path == "/api/v1/admin/deliveries/"+deliveryID.String()+"/status":
			writeJSON(t, w, http.StatusOK, map[string]any{"id": deliveryID.String(), "status": "falhou", "failure_reason": "Cliente ausente"})
		case r.URL.Path == "/api/v1/admin/customers/"+customerID.String()+"/anonymize":
			writeJSON(t, w, http.StatusOK, map[string]any{"id": customerID.String(), "name": "Cliente Anonimizado", "anonymized_at": "2026-11-29T18:00:00Z"})
		case r.URL.Path == "/api/v1/admin/production/batches":
			writeJSON(t, w, http.StatusCreated, map[string]any{"id": uuid.New().String(), "quantity_produced": 12})
		case r.URL.Path == "/api/v1/admin/stock/movements" && r.Method == http.MethodPost:
			writeJSON(t, w, http.StatusCreated, map[string]any{})
		case r.URL.Path == "/api/v1/admin/reports/sales":
			writeJSON(t, w, http.StatusOK, map[string]any{
				"summary": map[string]any{"orders_count": 3, "gross_revenue_cents": 15000},
			})
		case r.URL.Path == "/api/v1/admin/recipes/"+variantID.String():
			writeJSON(t, w, http.StatusOK, map[string]any{"product_variant_id": variantID.String(), "unit_cost_cents": 1234})
		case r.URL.Path == "/api/v1/admin/settings" && r.Method == http.MethodPut,
			r.URL.Path == "/api/v1/admin/settings" && r.Method == http.MethodPatch:
			writeJSON(t, w, http.StatusOK, map[string]any{"store_name": "Doce Atelier"})
		case r.URL.Path == "/api/v1/admin/users" && r.Method == http.MethodGet:
			writeJSON(t, w, http.StatusOK, map[string]any{
				"data": []map[string]any{{"id": userID.String(), "name": "Carlos", "role": "entregador", "active": true}},
				"meta": map[string]any{"page": 1, "page_size": 20, "total_items": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/admin/users" && r.Method == http.MethodPost:
			writeJSON(t, w, http.StatusCreated, map[string]any{"id": userID.String(), "name": "Carlos", "role": "entregador", "active": true})
		case r.URL.Path == "/api/v1/admin/materials/"+materialID.String() && r.Method == http.MethodDelete:
			writeJSON(t, w, http.StatusConflict, apiErrorBody("MATERIAL_IN_USE", "Insumo vinculado a fichas técnicas"))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, _ := newAuthedTestClient(t, srv, keyring.Tokens{AccessToken: "tok", RefreshToken: "rt"})
	ctx := context.Background()

	t.Run("ListDeliveries sends status and driver_id filters", func(t *testing.T) {
		status := DeliveryStatusPendente
		page := 2
		got, err := client.ListDeliveries(ctx, &AdminListDeliveriesParams{Status: &status, DriverId: &driverID, Page: &page})
		if err != nil {
			t.Fatalf("ListDeliveries() error: %v", err)
		}
		if len(got.Data) != 1 || got.Data[0].FeeCents != 800 || got.Data[0].ChangeForCents == nil || *got.Data[0].ChangeForCents != 10000 {
			t.Fatalf("unexpected deliveries payload: %+v", got.Data)
		}
		for _, want := range []string{"status=pendente", "driver_id=" + driverID.String(), "page=2"} {
			if !bytes.Contains([]byte(last.Query), []byte(want)) {
				t.Errorf("query %q missing %q", last.Query, want)
			}
		}
		if last.Auth != "Bearer tok" || last.Method != http.MethodGet {
			t.Errorf("unexpected request metadata: %+v", last)
		}
	})

	t.Run("AssignDeliveryDriver posts driver_id", func(t *testing.T) {
		got, err := client.AssignDeliveryDriver(ctx, deliveryID, AssignDeliveryDriverRequest{DriverId: driverID})
		if err != nil {
			t.Fatalf("AssignDeliveryDriver() error: %v", err)
		}
		if got.DriverId == nil || *got.DriverId != driverID {
			t.Fatalf("unexpected driver in response: %+v", got.DriverId)
		}
		if last.Body["driver_id"] != driverID.String() {
			t.Errorf("request body driver_id = %v, want %s", last.Body["driver_id"], driverID)
		}
	})

	t.Run("UpdateDeliveryStatus sends falhou with failure_reason", func(t *testing.T) {
		reason := "Cliente ausente"
		got, err := client.UpdateDeliveryStatus(ctx, deliveryID, UpdateDeliveryStatusRequest{Status: DeliveryStatusFalhou, FailureReason: &reason})
		if err != nil {
			t.Fatalf("UpdateDeliveryStatus() error: %v", err)
		}
		if got.Status != DeliveryStatusFalhou || got.FailureReason != reason {
			t.Fatalf("unexpected delivery: %+v", got)
		}
		if last.Body["status"] != "falhou" || last.Body["failure_reason"] != reason {
			t.Errorf("unexpected request body: %+v", last.Body)
		}
	})

	t.Run("AnonymizeCustomer hits LGPD endpoint", func(t *testing.T) {
		got, err := client.AnonymizeCustomer(ctx, customerID)
		if err != nil {
			t.Fatalf("AnonymizeCustomer() error: %v", err)
		}
		if got.AnonymizedAt == nil || got.Name != "Cliente Anonimizado" {
			t.Fatalf("unexpected anonymized customer: %+v", got)
		}
		if last.Method != http.MethodPost {
			t.Errorf("anonymize must be POST, got %s", last.Method)
		}
	})

	t.Run("CreateProductionBatch sends variant and quantity", func(t *testing.T) {
		got, err := client.CreateProductionBatch(ctx, CreateProductionBatchRequest{ProductVariantId: variantID, QuantityProduced: 12})
		if err != nil {
			t.Fatalf("CreateProductionBatch() error: %v", err)
		}
		if got.QuantityProduced != 12 {
			t.Fatalf("got quantity %d, want 12", got.QuantityProduced)
		}
		if last.Body["product_variant_id"] != variantID.String() || last.Body["quantity_produced"] != float64(12) {
			t.Errorf("unexpected request body: %+v", last.Body)
		}
	})

	t.Run("CreateStockMovement keeps milli quantity and unit", func(t *testing.T) {
		unit := MaterialInputUnitKg
		cost := int64(2599)
		_, err := client.CreateStockMovement(ctx, CreateStockMovementRequest{
			MovementType:   ManualStockMovementTypeEntradaCompra,
			TargetType:     Material,
			TargetId:       materialID,
			Quantity:       2500, // 2,5 kg expresso em milésimos
			Unit:           &unit,
			TotalCostCents: &cost,
		})
		if err != nil {
			t.Fatalf("CreateStockMovement() error: %v", err)
		}
		if last.Body["movement_type"] != "entrada_compra" || last.Body["quantity"] != float64(2500) ||
			last.Body["unit"] != "kg" || last.Body["total_cost_cents"] != float64(2599) || last.Body["target_type"] != "material" {
			t.Errorf("unexpected request body: %+v", last.Body)
		}
	})

	t.Run("GetSalesReport sends from/to/granularity query", func(t *testing.T) {
		from, to := "2026-11-01", "2026-11-29"
		gran := Week
		got, err := client.GetSalesReport(ctx, &AdminGetSalesReportParams{From: &from, To: &to, Granularity: &gran})
		if err != nil {
			t.Fatalf("GetSalesReport() error: %v", err)
		}
		if got == nil {
			t.Fatal("expected sales report payload")
		}
		for _, want := range []string{"from=2026-11-01", "to=2026-11-29", "granularity=week"} {
			if !bytes.Contains([]byte(last.Query), []byte(want)) {
				t.Errorf("query %q missing %q", last.Query, want)
			}
		}
	})

	t.Run("GetRecipe sends target_margin_bps simulation param", func(t *testing.T) {
		bps := 5000
		got, err := client.GetRecipe(ctx, variantID, &AdminGetRecipeParams{TargetMarginBps: &bps})
		if err != nil {
			t.Fatalf("GetRecipe() error: %v", err)
		}
		if got == nil {
			t.Fatal("expected recipe payload")
		}
		if last.Query != "target_margin_bps=5000" {
			t.Errorf("query = %q, want target_margin_bps=5000", last.Query)
		}
	})

	t.Run("UpdateStoreSettings sends partial body", func(t *testing.T) {
		name := "Doce Atelier"
		got, err := client.UpdateStoreSettings(ctx, UpdateStoreSettingsRequest{AutoHideOutOfStock: boolPtr(true), Description: &name})
		if err != nil {
			t.Fatalf("UpdateStoreSettings() error: %v", err)
		}
		if got == nil {
			t.Fatal("expected settings payload")
		}
		if last.Body["auto_hide_out_of_stock"] != true || last.Body["description"] != name {
			t.Errorf("unexpected request body: %+v", last.Body)
		}
		if _, present := last.Body["email"]; present {
			t.Errorf("omitted fields must not be serialized: %+v", last.Body)
		}
	})

	t.Run("ListUsers and CreateUser", func(t *testing.T) {
		users, err := client.ListUsers(ctx, &AdminListUsersParams{})
		if err != nil {
			t.Fatalf("ListUsers() error: %v", err)
		}
		if len(users.Data) != 1 || users.Data[0].Role != "entregador" {
			t.Fatalf("unexpected users payload: %+v", users.Data)
		}

		created, err := client.CreateUser(ctx, CreateUserRequest{Email: "carlos@doceria.com", Name: "Carlos", Password: "SenhaForte#123", Role: "entregador"})
		if err != nil {
			t.Fatalf("CreateUser() error: %v", err)
		}
		if created.Id != userID {
			t.Fatalf("got user id %s, want %s", created.Id, userID)
		}
		if last.Body["role"] != "entregador" || last.Body["email"] != "carlos@doceria.com" {
			t.Errorf("unexpected request body: %+v", last.Body)
		}
	})

	t.Run("DeleteMaterial maps 409 to APIError without refresh", func(t *testing.T) {
		err := client.DeleteMaterial(ctx, materialID)
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %T (%v)", err, err)
		}
		if apiErr.StatusCode != http.StatusConflict || apiErr.Code != "MATERIAL_IN_USE" || apiErr.Message != "Insumo vinculado a fichas técnicas" {
			t.Fatalf("unexpected APIError: %+v", apiErr)
		}
	})
}

func TestSessionClient_7BNoContentDeleteAnd401Retry(t *testing.T) {
	zoneID := uuid.New()
	var deleteCalls, refreshCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/delivery-zones/" + zoneID.String():
			deleteCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer fresh" {
				writeJSON(t, w, http.StatusUnauthorized, apiErrorBody("TOKEN_EXPIRED", "expirado"))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case "/api/v1/admin/auth/refresh":
			refreshCalls.Add(1)
			writeJSON(t, w, http.StatusOK, RefreshTokenResponse{AccessToken: "fresh", RefreshToken: "fresh-r", TokenType: "Bearer", ExpiresIn: 900})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, _ := newAuthedTestClient(t, srv, keyring.Tokens{AccessToken: "stale", RefreshToken: "r"})
	if err := client.DeleteDeliveryZone(context.Background(), zoneID); err != nil {
		t.Fatalf("DeleteDeliveryZone() error after 401 refresh: %v", err)
	}
	if deleteCalls.Load() != 2 || refreshCalls.Load() != 1 {
		t.Fatalf("expected 2 delete attempts + 1 refresh, got %d + %d", deleteCalls.Load(), refreshCalls.Load())
	}
}

func boolPtr(v bool) *bool { return &v }
