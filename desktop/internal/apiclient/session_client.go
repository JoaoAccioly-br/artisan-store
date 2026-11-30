package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
)

const defaultHTTPTimeout = 30 * time.Second

// ErrNoSession indica que não há tokens de sessão disponíveis no armazenamento local.
var ErrNoSession = errors.New("no active session tokens")

// APIError representa um erro estruturado retornado pela API central.
type APIError struct {
	StatusCode int            `json:"status_code"`
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	Details    map[string]any `json:"details,omitempty"`
}

// Error implementa a interface error exibindo a mensagem amigável retornada pela API.
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" && e.Code != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("erro na API (HTTP %d)", e.StatusCode)
}

// SessionClientOption permite personalizar dependências do SessionClient (útil em testes).
type SessionClientOption func(*SessionClient)

// WithSessionHTTPClient define o *http.Client utilizado pelo SessionClient.
func WithSessionHTTPClient(client *http.Client) SessionClientOption {
	return func(s *SessionClient) {
		if client != nil {
			s.httpClient = client
		}
	}
}

// WithOnSessionExpired registra um callback executado quando a renovação de sessão falha.
func WithOnSessionExpired(fn func()) SessionClientOption {
	return func(s *SessionClient) {
		s.onSessionExpired = fn
	}
}

// SessionClient encapsula o cliente OpenAPI mantendo tokens fora da WebView e
// deduplicando renovações de token 401 concorrentes com retry único.
type SessionClient struct {
	store            keyring.Store
	httpClient       *http.Client
	onSessionExpired func()

	mu         sync.RWMutex
	baseURL    string
	tokens     keyring.Tokens
	rawClient  *ClientWithResponses
	sessionErr bool

	refreshMu sync.Mutex
}

// NewSessionClient inicializa o cliente autenticado carregando baseURL e tokens do keyring.Store.
func NewSessionClient(store keyring.Store, opts ...SessionClientOption) (*SessionClient, error) {
	if store == nil {
		return nil, errors.New("keyring store cannot be nil")
	}

	sc := &SessionClient{
		store:      store,
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(sc)
		}
	}

	baseURL, err := store.GetAPIBaseURL()
	if err != nil {
		return nil, fmt.Errorf("load api base url: %w", err)
	}
	if strings.TrimSpace(baseURL) == "" {
		baseURL = keyring.DefaultAPIBaseURL
	}

	tokens, err := store.GetTokens()
	if err != nil {
		return nil, fmt.Errorf("load tokens: %w", err)
	}

	sc.baseURL = strings.TrimRight(baseURL, "/")
	sc.tokens = tokens
	if err := sc.rebuildClientLocked(); err != nil {
		return nil, err
	}

	return sc, nil
}

func (s *SessionClient) rebuildClientLocked() error {
	client, err := NewClientWithResponses(s.baseURL, WithHTTPClient(s.httpClient))
	if err != nil {
		return fmt.Errorf("create openapi client: %w", err)
	}
	s.rawClient = client
	return nil
}

// GetAPIBaseURL retorna a URL base da API atualmente configurada.
func (s *SessionClient) GetAPIBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

// SetAPIBaseURL atualiza a URL base da API no armazenamento local e recria o cliente HTTP.
func (s *SessionClient) SetAPIBaseURL(baseURL string) error {
	cleaned := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleaned == "" {
		return errors.New("api base url cannot be empty")
	}

	if err := s.store.SaveAPIBaseURL(cleaned); err != nil {
		return fmt.Errorf("save api base url: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.baseURL = cleaned
	return s.rebuildClientLocked()
}

// CurrentAccessToken retorna o access token atual em memória de forma segura para concorrência.
func (s *SessionClient) CurrentAccessToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens.AccessToken
}

func (s *SessionClient) currentTokens() keyring.Tokens {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens
}

func (s *SessionClient) getClient() *ClientWithResponses {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rawClient
}

func (s *SessionClient) saveTokens(tokens keyring.Tokens) error {
	if err := s.store.SaveTokens(tokens); err != nil {
		return fmt.Errorf("persist tokens: %w", err)
	}

	s.mu.Lock()
	s.tokens = tokens
	s.sessionErr = false
	s.mu.Unlock()
	return nil
}

func (s *SessionClient) clearSession(notifyExpired bool) (bool, error) {
	s.mu.Lock()
	hadSession := !s.tokens.IsEmpty()
	alreadyNotified := s.sessionErr
	s.tokens = keyring.Tokens{}
	if notifyExpired {
		s.sessionErr = true
	} else {
		s.sessionErr = false
	}
	s.mu.Unlock()

	clearErr := s.store.ClearTokens()
	shouldNotify := notifyExpired && hadSession && !alreadyNotified && s.onSessionExpired != nil
	return shouldNotify, clearErr
}

// Login autentica o funcionário na API e armazena os tokens no keyring.
func (s *SessionClient) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	client := s.getClient()
	resp, err := client.AdminLoginWithResponse(ctx, AdminLoginJSONRequestBody{
		Email:    openapi_types.Email(strings.TrimSpace(email)),
		Password: password,
	})
	if err != nil {
		return nil, fmt.Errorf("login request: %w", err)
	}
	if resp.HTTPResponse == nil {
		return nil, errors.New("empty login response")
	}
	if resp.HTTPResponse.StatusCode != http.StatusOK || resp.JSON200 == nil {
		return nil, decodeAPIError(resp.HTTPResponse.StatusCode, resp.Body)
	}

	if err := s.saveTokens(keyring.Tokens{
		AccessToken:  resp.JSON200.AccessToken,
		RefreshToken: resp.JSON200.RefreshToken,
	}); err != nil {
		return nil, err
	}

	return resp.JSON200, nil
}

// Logout revoga o refresh token na API (melhor esforço) e limpa as credenciais locais.
func (s *SessionClient) Logout(ctx context.Context) error {
	tokens := s.currentTokens()
	if strings.TrimSpace(tokens.RefreshToken) != "" && strings.TrimSpace(tokens.AccessToken) != "" {
		client := s.getClient()
		resp, err := client.AdminLogoutWithResponse(ctx, AdminLogoutJSONRequestBody{
			RefreshToken: tokens.RefreshToken,
		}, bearerEditor(tokens.AccessToken))
		if err == nil && resp != nil && resp.HTTPResponse != nil && resp.HTTPResponse.Body != nil {
			if closeErr := resp.HTTPResponse.Body.Close(); closeErr != nil {
				return fmt.Errorf("close logout response: %w", closeErr)
			}
		}
	}

	if _, err := s.clearSession(false); err != nil {
		return fmt.Errorf("clear session: %w", err)
	}
	return nil
}

// RestoreSession restaura a sessão a partir do keyring consultando /auth/me
// (com renovação automática se o access token já estiver expirado).
func (s *SessionClient) RestoreSession(ctx context.Context) (*UserResponse, error) {
	tokens, err := s.store.GetTokens()
	if err != nil {
		return nil, fmt.Errorf("read stored tokens: %w", err)
	}
	if tokens.IsEmpty() {
		return nil, ErrNoSession
	}

	s.mu.Lock()
	s.tokens = tokens
	s.sessionErr = false
	s.mu.Unlock()

	if strings.TrimSpace(tokens.AccessToken) == "" && strings.TrimSpace(tokens.RefreshToken) != "" {
		if _, refreshErr := s.RefreshAccessToken(ctx, ""); refreshErr != nil {
			return nil, refreshErr
		}
	}

	return s.GetMe(ctx)
}

// GetMe retorna os dados do funcionário autenticado.
func (s *SessionClient) GetMe(ctx context.Context) (*UserResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetMeResponse, error) {
			return client.AdminGetMeWithResponse(ctx, editor)
		},
		func(r *AdminGetMeResponse) (*http.Response, []byte, *UserResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// RefreshAccessToken renova o par de tokens de forma serializada/deduplicada quando um 401 ocorre.
func (s *SessionClient) RefreshAccessToken(ctx context.Context, failedAccessToken string) (string, error) {
	token, shouldNotify, err := s.refreshAccessTokenLocked(ctx, failedAccessToken)
	if shouldNotify && s.onSessionExpired != nil {
		s.onSessionExpired()
	}
	return token, err
}

func (s *SessionClient) refreshAccessTokenLocked(ctx context.Context, failedAccessToken string) (string, bool, error) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	current := s.currentTokens()
	if failedAccessToken != "" && current.AccessToken != "" && current.AccessToken != failedAccessToken {
		return current.AccessToken, false, nil
	}

	if strings.TrimSpace(current.RefreshToken) == "" {
		shouldNotify, clearErr := s.clearSession(true)
		if clearErr != nil {
			return "", shouldNotify, fmt.Errorf("clear expired session: %w", clearErr)
		}
		return "", shouldNotify, ErrNoSession
	}

	client := s.getClient()
	resp, err := client.AdminRefreshTokenWithResponse(ctx, AdminRefreshTokenJSONRequestBody{
		RefreshToken: current.RefreshToken,
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", false, err
		}
		shouldNotify, clearErr := s.clearSession(true)
		if clearErr != nil {
			return "", shouldNotify, fmt.Errorf("clear expired session: %w", clearErr)
		}
		return "", shouldNotify, fmt.Errorf("refresh token request: %w", err)
	}
	if resp.HTTPResponse == nil {
		shouldNotify, clearErr := s.clearSession(true)
		if clearErr != nil {
			return "", shouldNotify, fmt.Errorf("clear expired session: %w", clearErr)
		}
		return "", shouldNotify, errors.New("empty refresh token response")
	}
	if resp.HTTPResponse.Body != nil {
		if closeErr := resp.HTTPResponse.Body.Close(); closeErr != nil {
			return "", false, fmt.Errorf("close refresh response: %w", closeErr)
		}
	}
	if resp.HTTPResponse.StatusCode != http.StatusOK || resp.JSON200 == nil {
		shouldNotify, clearErr := s.clearSession(true)
		if clearErr != nil {
			return "", shouldNotify, fmt.Errorf("clear expired session: %w", clearErr)
		}
		return "", shouldNotify, decodeAPIError(resp.HTTPResponse.StatusCode, resp.Body)
	}

	rotated := keyring.Tokens{
		AccessToken:  resp.JSON200.AccessToken,
		RefreshToken: resp.JSON200.RefreshToken,
	}
	if saveErr := s.saveTokens(rotated); saveErr != nil {
		return "", false, saveErr
	}

	return rotated.AccessToken, false, nil
}

// ListOrders lista pedidos administrativos com paginação e filtros.
func (s *SessionClient) ListOrders(ctx context.Context, params *AdminListOrdersParams) (*PaginatedOrdersResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListOrdersResponse, error) {
			return client.AdminListOrdersWithResponse(ctx, params, editor)
		},
		func(r *AdminListOrdersResponse) (*http.Response, []byte, *PaginatedOrdersResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetOrder busca os detalhes administrativos completos de um pedido pelo ID.
func (s *SessionClient) GetOrder(ctx context.Context, id uuid.UUID) (*OrderResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetOrderResponse, error) {
			return client.AdminGetOrderWithResponse(ctx, id, editor)
		},
		func(r *AdminGetOrderResponse) (*http.Response, []byte, *OrderResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateAdminOrder cria um pedido interno (balcão, telefone ou WhatsApp).
func (s *SessionClient) CreateAdminOrder(ctx context.Context, req CreateAdminOrderRequest) (*OrderResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateOrderResponse, error) {
			return client.AdminCreateOrderWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateOrderResponse) (*http.Response, []byte, *OrderResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateOrderStatus avança o status de um pedido conforme a máquina de estados.
func (s *SessionClient) UpdateOrderStatus(ctx context.Context, id uuid.UUID, req UpdateOrderStatusRequest) (*OrderResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateOrderStatusResponse, error) {
			return client.AdminUpdateOrderStatusWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateOrderStatusResponse) (*http.Response, []byte, *OrderResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CancelOrder cancela um pedido não terminal aplicando a ação de estoque escolhida.
func (s *SessionClient) CancelOrder(ctx context.Context, id uuid.UUID, req CancelOrderRequest) (*OrderResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCancelOrderResponse, error) {
			return client.AdminCancelOrderWithResponse(ctx, id, req, editor)
		},
		func(r *AdminCancelOrderResponse) (*http.Response, []byte, *OrderResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetStoreSettings retorna as configurações atuais da loja.
func (s *SessionClient) GetStoreSettings(ctx context.Context) (*StoreSettingsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetSettingsResponse, error) {
			return client.AdminGetSettingsWithResponse(ctx, editor)
		},
		func(r *AdminGetSettingsResponse) (*http.Response, []byte, *StoreSettingsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListCategories lista categorias administrativas com paginação e filtro de status.
func (s *SessionClient) ListCategories(ctx context.Context, params *AdminListCategoriesParams) (*PaginatedCategoriesResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListCategoriesResponse, error) {
			return client.AdminListCategoriesWithResponse(ctx, params, editor)
		},
		func(r *AdminListCategoriesResponse) (*http.Response, []byte, *PaginatedCategoriesResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListProducts lista produtos administrativos com suas opções e saldos de estoque.
func (s *SessionClient) ListProducts(ctx context.Context, params *AdminListProductsParams) (*PaginatedProductsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListProductsResponse, error) {
			return client.AdminListProductsWithResponse(ctx, params, editor)
		},
		func(r *AdminListProductsResponse) (*http.Response, []byte, *PaginatedProductsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListCustomers lista cadastros de compradores com paginação e busca textual.
func (s *SessionClient) ListCustomers(ctx context.Context, params *AdminListCustomersParams) (*PaginatedCustomersResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListCustomersResponse, error) {
			return client.AdminListCustomersWithResponse(ctx, params, editor)
		},
		func(r *AdminListCustomersResponse) (*http.Response, []byte, *PaginatedCustomersResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListDeliveryZones lista zonas de entrega configuradas na loja.
func (s *SessionClient) ListDeliveryZones(ctx context.Context, params *AdminListDeliveryZonesParams) (*PaginatedDeliveryZonesResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListDeliveryZonesResponse, error) {
			return client.AdminListDeliveryZonesWithResponse(ctx, params, editor)
		},
		func(r *AdminListDeliveryZonesResponse) (*http.Response, []byte, *PaginatedDeliveryZonesResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// QuoteDelivery consulta a cotação pública de entrega por CEP e/ou bairro.
func (s *SessionClient) QuoteDelivery(ctx context.Context, req DeliveryQuoteRequest) (*DeliveryQuoteResponse, error) {
	client := s.getClient()
	resp, err := client.PublicQuoteDeliveryWithResponse(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("quote delivery request: %w", err)
	}
	if resp.HTTPResponse == nil {
		return nil, errors.New("empty delivery quote response")
	}
	if resp.HTTPResponse.StatusCode != http.StatusOK || resp.JSON200 == nil {
		return nil, decodeAPIError(resp.HTTPResponse.StatusCode, resp.Body)
	}
	return resp.JSON200, nil
}

// ListDeliveries lista entregas administrativas com paginação e filtros opcionais.
func (s *SessionClient) ListDeliveries(ctx context.Context, params *AdminListDeliveriesParams) (*PaginatedDeliveriesResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListDeliveriesResponse, error) {
			return client.AdminListDeliveriesWithResponse(ctx, params, editor)
		},
		func(r *AdminListDeliveriesResponse) (*http.Response, []byte, *PaginatedDeliveriesResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetDelivery busca os detalhes completos de uma entrega pelo ID.
func (s *SessionClient) GetDelivery(ctx context.Context, id uuid.UUID) (*DeliveryResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetDeliveryResponse, error) {
			return client.AdminGetDeliveryWithResponse(ctx, id, editor)
		},
		func(r *AdminGetDeliveryResponse) (*http.Response, []byte, *DeliveryResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// AssignDeliveryDriver atribui ou reatribui um entregador à entrega informada.
func (s *SessionClient) AssignDeliveryDriver(ctx context.Context, id uuid.UUID, req AssignDeliveryDriverRequest) (*DeliveryResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminAssignDeliveryDriverResponse, error) {
			return client.AdminAssignDeliveryDriverWithResponse(ctx, id, req, editor)
		},
		func(r *AdminAssignDeliveryDriverResponse) (*http.Response, []byte, *DeliveryResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// UpdateDeliveryStatus atualiza a situação da entrega e sincroniza o pedido.
func (s *SessionClient) UpdateDeliveryStatus(ctx context.Context, id uuid.UUID, req UpdateDeliveryStatusRequest) (*DeliveryResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateDeliveryStatusResponse, error) {
			return client.AdminUpdateDeliveryStatusWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateDeliveryStatusResponse) (*http.Response, []byte, *DeliveryResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateDeliveryZone cadastra uma nova zona de entrega.
func (s *SessionClient) CreateDeliveryZone(ctx context.Context, req CreateDeliveryZoneRequest) (*DeliveryZoneResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateDeliveryZoneResponse, error) {
			return client.AdminCreateDeliveryZoneWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateDeliveryZoneResponse) (*http.Response, []byte, *DeliveryZoneResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateDeliveryZone atualiza os dados de uma zona de entrega existente.
func (s *SessionClient) UpdateDeliveryZone(ctx context.Context, id uuid.UUID, req UpdateDeliveryZoneRequest) (*DeliveryZoneResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateDeliveryZoneResponse, error) {
			return client.AdminUpdateDeliveryZoneWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateDeliveryZoneResponse) (*http.Response, []byte, *DeliveryZoneResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteDeliveryZone remove uma zona de entrega sem entregas vinculadas.
func (s *SessionClient) DeleteDeliveryZone(ctx context.Context, id uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteDeliveryZoneResponse, error) {
			return client.AdminDeleteDeliveryZoneWithResponse(ctx, id, editor)
		},
		func(r *AdminDeleteDeliveryZoneResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// CreateCategory cadastra uma nova categoria de produtos.
func (s *SessionClient) CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateCategoryResponse, error) {
			return client.AdminCreateCategoryWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateCategoryResponse) (*http.Response, []byte, *CategoryResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateCategory atualiza uma categoria de produtos.
func (s *SessionClient) UpdateCategory(ctx context.Context, id uuid.UUID, req UpdateCategoryRequest) (*CategoryResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateCategoryResponse, error) {
			return client.AdminUpdateCategoryWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateCategoryResponse) (*http.Response, []byte, *CategoryResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteCategory remove uma categoria sem produtos vinculados.
func (s *SessionClient) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteCategoryResponse, error) {
			return client.AdminDeleteCategoryWithResponse(ctx, id, editor)
		},
		func(r *AdminDeleteCategoryResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// CreateProduct cadastra um novo produto com opções iniciais.
func (s *SessionClient) CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateProductResponse, error) {
			return client.AdminCreateProductWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateProductResponse) (*http.Response, []byte, *ProductResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateProduct atualiza dados cadastrais de um produto.
func (s *SessionClient) UpdateProduct(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*ProductResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateProductResponse, error) {
			return client.AdminUpdateProductWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateProductResponse) (*http.Response, []byte, *ProductResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteProduct remove um produto e suas opções.
func (s *SessionClient) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteProductResponse, error) {
			return client.AdminDeleteProductWithResponse(ctx, id, editor)
		},
		func(r *AdminDeleteProductResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// UploadProductImage envia a imagem do produto em multipart/form-data (campo "file")
// preservando os bytes do corpo para retry único após renovação 401.
func (s *SessionClient) UploadProductImage(ctx context.Context, productID uuid.UUID, filename string, data []byte) (*ProductResponse, error) {
	if len(data) == 0 {
		return nil, errors.New("imagem não pode estar vazia")
	}
	cleanName := filepath.Base(strings.TrimSpace(filename))
	if cleanName == "" || cleanName == "." || cleanName == "/" {
		cleanName = "image.png"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", cleanName)
	if err != nil {
		return nil, fmt.Errorf("create multipart form file: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return nil, fmt.Errorf("write multipart image bytes: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	contentType := writer.FormDataContentType()
	payloadBytes := buf.Bytes()

	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUploadProductImageResponse, error) {
			return client.AdminUploadProductImageWithBodyWithResponse(ctx, productID, contentType, bytes.NewReader(payloadBytes), editor)
		},
		func(r *AdminUploadProductImageResponse) (*http.Response, []byte, *ProductResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateProductVariant adiciona uma nova variante a um produto existente.
func (s *SessionClient) CreateProductVariant(ctx context.Context, productID uuid.UUID, req CreateVariantRequest) (*ProductVariantResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateProductVariantResponse, error) {
			return client.AdminCreateProductVariantWithResponse(ctx, productID, req, editor)
		},
		func(r *AdminCreateProductVariantResponse) (*http.Response, []byte, *ProductVariantResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateProductVariant atualiza os dados de uma variante de produto.
func (s *SessionClient) UpdateProductVariant(ctx context.Context, productID, variantID uuid.UUID, req UpdateVariantRequest) (*ProductVariantResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateProductVariantResponse, error) {
			return client.AdminUpdateProductVariantWithResponse(ctx, productID, variantID, req, editor)
		},
		func(r *AdminUpdateProductVariantResponse) (*http.Response, []byte, *ProductVariantResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteProductVariant remove uma variante de produto.
func (s *SessionClient) DeleteProductVariant(ctx context.Context, productID, variantID uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteProductVariantResponse, error) {
			return client.AdminDeleteProductVariantWithResponse(ctx, productID, variantID, editor)
		},
		func(r *AdminDeleteProductVariantResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// ListSuppliers lista fornecedores com paginação e filtros.
func (s *SessionClient) ListSuppliers(ctx context.Context, params *AdminListSuppliersParams) (*PaginatedSuppliersResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListSuppliersResponse, error) {
			return client.AdminListSuppliersWithResponse(ctx, params, editor)
		},
		func(r *AdminListSuppliersResponse) (*http.Response, []byte, *PaginatedSuppliersResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateSupplier cadastra um novo fornecedor.
func (s *SessionClient) CreateSupplier(ctx context.Context, req CreateSupplierRequest) (*SupplierResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateSupplierResponse, error) {
			return client.AdminCreateSupplierWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateSupplierResponse) (*http.Response, []byte, *SupplierResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateSupplier atualiza dados de um fornecedor existente.
func (s *SessionClient) UpdateSupplier(ctx context.Context, id uuid.UUID, req UpdateSupplierRequest) (*SupplierResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateSupplierResponse, error) {
			return client.AdminUpdateSupplierWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateSupplierResponse) (*http.Response, []byte, *SupplierResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteSupplier remove um fornecedor sem insumos vinculados.
func (s *SessionClient) DeleteSupplier(ctx context.Context, id uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteSupplierResponse, error) {
			return client.AdminDeleteSupplierWithResponse(ctx, id, editor)
		},
		func(r *AdminDeleteSupplierResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// ListMaterials lista insumos cadastrados com paginação e filtros.
func (s *SessionClient) ListMaterials(ctx context.Context, params *AdminListMaterialsParams) (*PaginatedMaterialsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListMaterialsResponse, error) {
			return client.AdminListMaterialsWithResponse(ctx, params, editor)
		},
		func(r *AdminListMaterialsResponse) (*http.Response, []byte, *PaginatedMaterialsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateMaterial cadastra um novo insumo.
func (s *SessionClient) CreateMaterial(ctx context.Context, req CreateMaterialRequest) (*MaterialResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateMaterialResponse, error) {
			return client.AdminCreateMaterialWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateMaterialResponse) (*http.Response, []byte, *MaterialResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateMaterial atualiza dados cadastrais e estoque mínimo de um insumo.
func (s *SessionClient) UpdateMaterial(ctx context.Context, id uuid.UUID, req UpdateMaterialRequest) (*MaterialResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateMaterialResponse, error) {
			return client.AdminUpdateMaterialWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateMaterialResponse) (*http.Response, []byte, *MaterialResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteMaterial remove um insumo sem vínculos ativos.
func (s *SessionClient) DeleteMaterial(ctx context.Context, id uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteMaterialResponse, error) {
			return client.AdminDeleteMaterialWithResponse(ctx, id, editor)
		},
		func(r *AdminDeleteMaterialResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// ListRecipes lista fichas técnicas com cálculo de custo e margem.
func (s *SessionClient) ListRecipes(ctx context.Context, params *AdminListRecipesParams) (*PaginatedRecipesResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListRecipesResponse, error) {
			return client.AdminListRecipesWithResponse(ctx, params, editor)
		},
		func(r *AdminListRecipesResponse) (*http.Response, []byte, *PaginatedRecipesResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetRecipe consulta a ficha técnica de uma variante com simulação opcional de margem.
func (s *SessionClient) GetRecipe(ctx context.Context, variantID uuid.UUID, params *AdminGetRecipeParams) (*RecipeResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetRecipeResponse, error) {
			return client.AdminGetRecipeWithResponse(ctx, variantID, params, editor)
		},
		func(r *AdminGetRecipeResponse) (*http.Response, []byte, *RecipeResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// UpsertRecipe cria ou substitui a ficha técnica de uma variante.
func (s *SessionClient) UpsertRecipe(ctx context.Context, variantID uuid.UUID, req UpsertRecipeRequest) (*RecipeResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpsertRecipeResponse, error) {
			return client.AdminUpsertRecipeWithResponse(ctx, variantID, req, editor)
		},
		func(r *AdminUpsertRecipeResponse) (*http.Response, []byte, *RecipeResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteRecipe remove a ficha técnica de uma variante.
func (s *SessionClient) DeleteRecipe(ctx context.Context, variantID uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteRecipeResponse, error) {
			return client.AdminDeleteRecipeWithResponse(ctx, variantID, editor)
		},
		func(r *AdminDeleteRecipeResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// ListProductionBatches lista lotes de produção registrados.
func (s *SessionClient) ListProductionBatches(ctx context.Context, params *AdminListProductionBatchesParams) (*PaginatedProductionBatchesResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListProductionBatchesResponse, error) {
			return client.AdminListProductionBatchesWithResponse(ctx, params, editor)
		},
		func(r *AdminListProductionBatchesResponse) (*http.Response, []byte, *PaginatedProductionBatchesResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateProductionBatch registra um novo lote de produção consumindo insumos da ficha técnica.
func (s *SessionClient) CreateProductionBatch(ctx context.Context, req CreateProductionBatchRequest) (*ProductionBatchResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateProductionBatchResponse, error) {
			return client.AdminCreateProductionBatchWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateProductionBatchResponse) (*http.Response, []byte, *ProductionBatchResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// ListStockMovements lista movimentações de estoque de insumos e produtos.
func (s *SessionClient) ListStockMovements(ctx context.Context, params *AdminListStockMovementsParams) (*PaginatedStockMovementsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListStockMovementsResponse, error) {
			return client.AdminListStockMovementsWithResponse(ctx, params, editor)
		},
		func(r *AdminListStockMovementsResponse) (*http.Response, []byte, *PaginatedStockMovementsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateStockMovement registra uma movimentação manual de estoque (compra, ajuste ou perda).
func (s *SessionClient) CreateStockMovement(ctx context.Context, req CreateStockMovementRequest) (*CreateStockMovementResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateStockMovementResponse, error) {
			return client.AdminCreateStockMovementWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateStockMovementResponse) (*http.Response, []byte, *CreateStockMovementResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// ListStockAlerts retorna insumos e itens com estoque disponível igual ou inferior ao mínimo.
func (s *SessionClient) ListStockAlerts(ctx context.Context) (*StockAlertsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListStockAlertsResponse, error) {
			return client.AdminListStockAlertsWithResponse(ctx, editor)
		},
		func(r *AdminListStockAlertsResponse) (*http.Response, []byte, *StockAlertsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetCustomer busca os detalhes de um cliente incluindo seus endereços cadastrados.
func (s *SessionClient) GetCustomer(ctx context.Context, id uuid.UUID) (*CustomerDetailResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetCustomerResponse, error) {
			return client.AdminGetCustomerWithResponse(ctx, id, editor)
		},
		func(r *AdminGetCustomerResponse) (*http.Response, []byte, *CustomerDetailResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateCustomer cadastra um novo cliente.
func (s *SessionClient) CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*CustomerResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateCustomerResponse, error) {
			return client.AdminCreateCustomerWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateCustomerResponse) (*http.Response, []byte, *CustomerResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateCustomer atualiza os dados cadastrais de um cliente.
func (s *SessionClient) UpdateCustomer(ctx context.Context, id uuid.UUID, req UpdateCustomerRequest) (*CustomerResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateCustomerResponse, error) {
			return client.AdminUpdateCustomerWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateCustomerResponse) (*http.Response, []byte, *CustomerResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListCustomerOrders lista o histórico paginado de pedidos de um cliente.
func (s *SessionClient) ListCustomerOrders(ctx context.Context, id uuid.UUID, params *AdminListCustomerOrdersParams) (*PaginatedOrdersResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListCustomerOrdersResponse, error) {
			return client.AdminListCustomerOrdersWithResponse(ctx, id, params, editor)
		},
		func(r *AdminListCustomerOrdersResponse) (*http.Response, []byte, *PaginatedOrdersResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// AnonymizeCustomer anonimiza os dados pessoais de um cliente em conformidade com a LGPD.
func (s *SessionClient) AnonymizeCustomer(ctx context.Context, id uuid.UUID) (*CustomerResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminAnonymizeCustomerResponse, error) {
			return client.AdminAnonymizeCustomerWithResponse(ctx, id, editor)
		},
		func(r *AdminAnonymizeCustomerResponse) (*http.Response, []byte, *CustomerResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListCustomerAddresses lista os endereços cadastrados de um cliente.
func (s *SessionClient) ListCustomerAddresses(ctx context.Context, id uuid.UUID) (*CustomerAddressListResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListCustomerAddressesResponse, error) {
			return client.AdminListCustomerAddressesWithResponse(ctx, id, editor)
		},
		func(r *AdminListCustomerAddressesResponse) (*http.Response, []byte, *CustomerAddressListResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateCustomerAddress adiciona um novo endereço ao cadastro de um cliente.
func (s *SessionClient) CreateCustomerAddress(ctx context.Context, customerID uuid.UUID, req CreateCustomerAddressRequest) (*CustomerAddressResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateCustomerAddressResponse, error) {
			return client.AdminCreateCustomerAddressWithResponse(ctx, customerID, req, editor)
		},
		func(r *AdminCreateCustomerAddressResponse) (*http.Response, []byte, *CustomerAddressResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateCustomerAddress atualiza um endereço existente de um cliente.
func (s *SessionClient) UpdateCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID, req UpdateCustomerAddressRequest) (*CustomerAddressResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateCustomerAddressResponse, error) {
			return client.AdminUpdateCustomerAddressWithResponse(ctx, customerID, addressID, req, editor)
		},
		func(r *AdminUpdateCustomerAddressResponse) (*http.Response, []byte, *CustomerAddressResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// DeleteCustomerAddress remove um endereço de um cliente.
func (s *SessionClient) DeleteCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID) error {
	return doAuthNoContentRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminDeleteCustomerAddressResponse, error) {
			return client.AdminDeleteCustomerAddressWithResponse(ctx, customerID, addressID, editor)
		},
		func(r *AdminDeleteCustomerAddressResponse) (*http.Response, []byte) {
			return r.HTTPResponse, r.Body
		},
		http.StatusNoContent,
	)
}

// GetSalesReport consulta o relatório gerencial de vendas e série temporal.
func (s *SessionClient) GetSalesReport(ctx context.Context, params *AdminGetSalesReportParams) (*SalesReportResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetSalesReportResponse, error) {
			return client.AdminGetSalesReportWithResponse(ctx, params, editor)
		},
		func(r *AdminGetSalesReportResponse) (*http.Response, []byte, *SalesReportResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetTopProductsReport consulta o ranking de produtos mais vendidos no período.
func (s *SessionClient) GetTopProductsReport(ctx context.Context, params *AdminGetTopProductsReportParams) (*TopProductsReportResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetTopProductsReportResponse, error) {
			return client.AdminGetTopProductsReportWithResponse(ctx, params, editor)
		},
		func(r *AdminGetTopProductsReportResponse) (*http.Response, []byte, *TopProductsReportResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetMarginsReport consulta o relatório de margens reais calculadas sobre snapshots históricos.
func (s *SessionClient) GetMarginsReport(ctx context.Context, params *AdminGetMarginsReportParams) (*MarginsReportResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetMarginsReportResponse, error) {
			return client.AdminGetMarginsReportWithResponse(ctx, params, editor)
		},
		func(r *AdminGetMarginsReportResponse) (*http.Response, []byte, *MarginsReportResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// GetStockReport consulta a posição e valoração de estoque de insumos e produtos.
func (s *SessionClient) GetStockReport(ctx context.Context, params *AdminGetStockReportParams) (*StockReportResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminGetStockReportResponse, error) {
			return client.AdminGetStockReportWithResponse(ctx, params, editor)
		},
		func(r *AdminGetStockReportResponse) (*http.Response, []byte, *StockReportResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// UpdateStoreSettings atualiza as configurações operacionais da loja.
func (s *SessionClient) UpdateStoreSettings(ctx context.Context, req UpdateStoreSettingsRequest) (*StoreSettingsResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateSettingsResponse, error) {
			return client.AdminUpdateSettingsWithResponse(ctx, req, editor)
		},
		func(r *AdminUpdateSettingsResponse) (*http.Response, []byte, *StoreSettingsResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// ListUsers lista funcionários cadastrados com paginação e filtro de papel.
func (s *SessionClient) ListUsers(ctx context.Context, params *AdminListUsersParams) (*PaginatedUsersResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminListUsersResponse, error) {
			return client.AdminListUsersWithResponse(ctx, params, editor)
		},
		func(r *AdminListUsersResponse) (*http.Response, []byte, *PaginatedUsersResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

// CreateUser cadastra um novo usuário interno.
func (s *SessionClient) CreateUser(ctx context.Context, req CreateUserRequest) (*UserResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminCreateUserResponse, error) {
			return client.AdminCreateUserWithResponse(ctx, req, editor)
		},
		func(r *AdminCreateUserResponse) (*http.Response, []byte, *UserResponse) {
			return r.HTTPResponse, r.Body, r.JSON201
		},
		http.StatusCreated,
	)
}

// UpdateUser atualiza dados, papel, status ativo ou senha de um funcionário.
func (s *SessionClient) UpdateUser(ctx context.Context, id uuid.UUID, req UpdateUserRequest) (*UserResponse, error) {
	return doAuthRequest(ctx, s,
		func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (*AdminUpdateUserResponse, error) {
			return client.AdminUpdateUserWithResponse(ctx, id, req, editor)
		},
		func(r *AdminUpdateUserResponse) (*http.Response, []byte, *UserResponse) {
			return r.HTTPResponse, r.Body, r.JSON200
		},
		http.StatusOK,
	)
}

func doAuthRequest[R any, T any](
	ctx context.Context,
	s *SessionClient,
	call func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (R, error),
	extract func(resp R) (*http.Response, []byte, *T),
	expectedStatus int,
) (*T, error) {
	var payload *T
	err := executeAuthRequest(ctx, s, call, func(resp R) (*http.Response, []byte) {
		httpResp, body, parsed := extract(resp)
		payload = parsed
		return httpResp, body
	}, expectedStatus)
	if err != nil {
		return nil, err
	}
	if payload == nil {
		return nil, errors.New("empty decoded api payload")
	}
	return payload, nil
}

func doAuthNoContentRequest[R any](
	ctx context.Context,
	s *SessionClient,
	call func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (R, error),
	extract func(resp R) (*http.Response, []byte),
	expectedStatus int,
) error {
	return executeAuthRequest(ctx, s, call, extract, expectedStatus)
}

func executeAuthRequest[R any](
	ctx context.Context,
	s *SessionClient,
	call func(ctx context.Context, client *ClientWithResponses, editor RequestEditorFn) (R, error),
	extract func(resp R) (*http.Response, []byte),
	expectedStatus int,
) error {
	token := s.CurrentAccessToken()
	if strings.TrimSpace(token) == "" {
		refreshed, err := s.RefreshAccessToken(ctx, "")
		if err != nil {
			return err
		}
		token = refreshed
	}

	client := s.getClient()
	resp, err := call(ctx, client, bearerEditor(token))
	if err != nil {
		return fmt.Errorf("api request: %w", err)
	}

	httpResp, body := extract(resp)
	if httpResp == nil {
		return errors.New("empty api response")
	}
	closeRespBody(httpResp)

	if httpResp.StatusCode == http.StatusUnauthorized {
		newToken, refreshErr := s.RefreshAccessToken(ctx, token)
		if refreshErr != nil {
			return refreshErr
		}

		client = s.getClient()
		resp, err = call(ctx, client, bearerEditor(newToken))
		if err != nil {
			return fmt.Errorf("api retry request: %w", err)
		}
		httpResp, body = extract(resp)
		if httpResp == nil {
			return errors.New("empty api retry response")
		}
		closeRespBody(httpResp)
	}

	if httpResp.StatusCode != expectedStatus {
		return decodeAPIError(httpResp.StatusCode, body)
	}
	return nil
}

func closeRespBody(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	if err := resp.Body.Close(); err != nil {
		return
	}
}

func bearerEditor(token string) RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		if strings.TrimSpace(token) != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return nil
	}
}

func decodeAPIError(statusCode int, body []byte) error {
	var errResp ErrorResponse
	if len(body) > 0 && json.Unmarshal(body, &errResp) == nil && (errResp.Error.Code != "" || errResp.Error.Message != "") {
		apiErr := &APIError{
			StatusCode: statusCode,
			Code:       errResp.Error.Code,
			Message:    errResp.Error.Message,
		}
		if errResp.Error.Details != nil {
			apiErr.Details = *errResp.Error.Details
		}
		return apiErr
	}

	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(statusCode)
	}
	return &APIError{
		StatusCode: statusCode,
		Code:       fmt.Sprintf("HTTP_%d", statusCode),
		Message:    msg,
	}
}
