package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
)

func writeJSON(t *testing.T, w http.ResponseWriter, status int, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("encode test response: %v", err)
	}
}

func TestSessionClient_LoginBearerAndLogout(t *testing.T) {
	userID := uuid.New()
	var sawLogoutAuth atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/auth/login":
			var req LoginRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode login request: %v", err)
			}
			if string(req.Email) != "admin@doceria.com" || req.Password != "SenhaForte#123" {
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{
						"code":    "INVALID_CREDENTIALS",
						"message": "E-mail ou senha inválidos",
					},
				})
				return
			}
			writeJSON(t, w, http.StatusOK, LoginResponse{
				AccessToken:  "access-token-1",
				RefreshToken: "refresh-token-1",
				TokenType:    "Bearer",
				ExpiresIn:    900,
				User: UserResponse{
					Id:        userID,
					Name:      "Maria",
					Email:     "admin@doceria.com",
					Role:      "admin",
					Active:    true,
					CreatedAt: time.Now().UTC(),
					UpdatedAt: time.Now().UTC(),
				},
			})

		case "/api/v1/admin/auth/me":
			if got := r.Header.Get("Authorization"); got != "Bearer access-token-1" {
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{"code": "UNAUTHORIZED", "message": "Token ausente"},
				})
				return
			}
			writeJSON(t, w, http.StatusOK, UserResponse{
				Id:        userID,
				Name:      "Maria",
				Email:     "admin@doceria.com",
				Role:      "admin",
				Active:    true,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			})

		case "/api/v1/admin/auth/logout":
			if r.Header.Get("Authorization") == "Bearer access-token-1" {
				sawLogoutAuth.Store(true)
			}
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}

	client, err := NewSessionClient(store)
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	loginResp, err := client.Login(context.Background(), " admin@doceria.com ", "SenhaForte#123")
	if err != nil {
		t.Fatalf("Login() error: %v", err)
	}
	if loginResp.User.Id != userID {
		t.Fatalf("got user id %s, want %s", loginResp.User.Id, userID)
	}

	stored, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() error: %v", err)
	}
	if stored.AccessToken != "access-token-1" || stored.RefreshToken != "refresh-token-1" {
		t.Fatalf("unexpected stored tokens: %+v", stored)
	}

	me, err := client.GetMe(context.Background())
	if err != nil {
		t.Fatalf("GetMe() error: %v", err)
	}
	if me.Name != "Maria" {
		t.Fatalf("got me.Name %q, want Maria", me.Name)
	}

	if logoutErr := client.Logout(context.Background()); logoutErr != nil {
		t.Fatalf("Logout() error: %v", logoutErr)
	}
	if !sawLogoutAuth.Load() {
		t.Fatal("expected logout request to include Bearer authorization header")
	}
	afterLogout, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() after logout error: %v", err)
	}
	if !afterLogout.IsEmpty() {
		t.Fatalf("expected cleared tokens after logout, got %+v", afterLogout)
	}
}

func TestSessionClient_Concurrent401SingleflightRefreshAndRetry(t *testing.T) {
	const workers = 12
	userID := uuid.New()

	var refreshCalls atomic.Int32
	var hit401Count atomic.Int32
	var barrier sync.WaitGroup
	barrier.Add(workers)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/auth/me":
			auth := r.Header.Get("Authorization")
			if auth == "Bearer expired-access" {
				hit401Count.Add(1)
				// Force all N goroutines to hit 401 before any refreshes complete.
				barrier.Done()
				barrier.Wait()
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{"code": "TOKEN_EXPIRED", "message": "Access token expirado"},
				})
				return
			}
			if auth != "Bearer fresh-access" {
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{"code": "INVALID_TOKEN", "message": "Token inválido"},
				})
				return
			}
			writeJSON(t, w, http.StatusOK, UserResponse{
				Id:        userID,
				Name:      "Ana",
				Email:     "ana@doceria.com",
				Role:      "atendente",
				Active:    true,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			})

		case "/api/v1/admin/auth/refresh":
			calls := refreshCalls.Add(1)
			var req RefreshTokenRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode refresh req: %v", err)
			}
			if req.RefreshToken != "old-refresh" {
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{"code": "REFRESH_REVOKED", "message": "Refresh inválido"},
				})
				return
			}
			if calls > 1 {
				writeJSON(t, w, http.StatusUnauthorized, map[string]any{
					"error": map[string]any{"code": "REFRESH_REUSED", "message": "Token rotacionado já usado"},
				})
				return
			}
			// Small delay to ensure concurrent callers wait behind refreshMu.
			time.Sleep(20 * time.Millisecond)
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

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}
	if err := store.SaveTokens(keyring.Tokens{
		AccessToken:  "expired-access",
		RefreshToken: "old-refresh",
	}); err != nil {
		t.Fatalf("SaveTokens error: %v", err)
	}

	var expiredCalls atomic.Int32
	client, err := NewSessionClient(store, WithOnSessionExpired(func() {
		expiredCalls.Add(1)
	}))
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			me, callErr := client.GetMe(context.Background())
			if callErr != nil {
				errs <- callErr
				return
			}
			if me.Id != userID {
				errs <- errors.New("unexpected user id")
			}
		}()
	}
	wg.Wait()
	close(errs)

	for callErr := range errs {
		t.Fatalf("concurrent GetMe() failed: %v", callErr)
	}

	if got := hit401Count.Load(); got != workers {
		t.Fatalf("expected %d initial 401 responses, got %d", workers, got)
	}
	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 /auth/refresh call under singleflight, got %d", got)
	}
	if got := expiredCalls.Load(); got != 0 {
		t.Fatalf("did not expect onSessionExpired to be called, got %d", got)
	}

	persisted, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() error: %v", err)
	}
	if persisted.AccessToken != "fresh-access" || persisted.RefreshToken != "fresh-refresh" {
		t.Fatalf("expected rotated tokens in keyring, got %+v", persisted)
	}
}

func TestSessionClient_RefreshFailureClearsKeyringAndEmitsSessionExpired(t *testing.T) {
	var expiredCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/orders":
			writeJSON(t, w, http.StatusUnauthorized, map[string]any{
				"error": map[string]any{
					"code":    "TOKEN_EXPIRED",
					"message": "Token expirado",
				},
			})
		case "/api/v1/admin/auth/refresh":
			writeJSON(t, w, http.StatusUnauthorized, map[string]any{
				"error": map[string]any{
					"code":    "REFRESH_TOKEN_EXPIRED",
					"message": "Sessão expirada",
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}
	if err := store.SaveTokens(keyring.Tokens{
		AccessToken:  "expired-access",
		RefreshToken: "expired-refresh",
	}); err != nil {
		t.Fatalf("SaveTokens error: %v", err)
	}

	client, err := NewSessionClient(store, WithOnSessionExpired(func() {
		expiredCalls.Add(1)
	}))
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	_, err = client.ListOrders(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error when refresh fails, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T (%v)", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "REFRESH_TOKEN_EXPIRED" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}

	if got := expiredCalls.Load(); got != 1 {
		t.Fatalf("expected onSessionExpired to be called once, got %d", got)
	}

	tokens, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() error: %v", err)
	}
	if !tokens.IsEmpty() {
		t.Fatalf("expected keyring tokens to be cleared on refresh failure, got %+v", tokens)
	}
	if tok := client.CurrentAccessToken(); tok != "" {
		t.Fatalf("expected empty in-memory access token, got %q", tok)
	}
}

func TestSessionClient_StructuredAndFallbackAPIErrorDecoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/public/delivery/quote":
			writeJSON(t, w, http.StatusConflict, map[string]any{
				"error": map[string]any{
					"code":    "DELIVERY_ZONE_NOT_COVERED",
					"message": "Bairro fora da área de entrega",
					"details": map[string]any{
						"zip_code": "99999-000",
					},
				},
			})
		case "/api/v1/admin/orders":
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("upstream gateway timeout"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}
	if err := store.SaveTokens(keyring.Tokens{AccessToken: "ok", RefreshToken: "rt"}); err != nil {
		t.Fatalf("SaveTokens error: %v", err)
	}

	client, err := NewSessionClient(store)
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	zip := "99999-000"
	_, err = client.QuoteDelivery(context.Background(), DeliveryQuoteRequest{ZipCode: &zip})
	if err == nil {
		t.Fatal("expected structured error from QuoteDelivery")
	}
	var quoteErr *APIError
	if !errors.As(err, &quoteErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if quoteErr.StatusCode != http.StatusConflict || quoteErr.Code != "DELIVERY_ZONE_NOT_COVERED" {
		t.Fatalf("unexpected structured APIError: %+v", quoteErr)
	}
	if quoteErr.Details["zip_code"] != "99999-000" {
		t.Fatalf("expected details.zip_code, got %+v", quoteErr.Details)
	}

	_, err = client.ListOrders(context.Background(), nil)
	if err == nil {
		t.Fatal("expected fallback error from ListOrders")
	}
	var gwErr *APIError
	if !errors.As(err, &gwErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if gwErr.StatusCode != http.StatusBadGateway || gwErr.Code != "HTTP_502" || gwErr.Message != "upstream gateway timeout" {
		t.Fatalf("unexpected fallback APIError: %+v", gwErr)
	}
}

func TestSessionClient_RestoreSessionNoTokensAndRefreshOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/auth/refresh":
			writeJSON(t, w, http.StatusOK, RefreshTokenResponse{
				AccessToken:  "restored-access",
				RefreshToken: "restored-refresh",
				TokenType:    "Bearer",
				ExpiresIn:    900,
			})
		case "/api/v1/admin/auth/me":
			if r.Header.Get("Authorization") != "Bearer restored-access" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			writeJSON(t, w, http.StatusOK, UserResponse{
				Id:        uuid.New(),
				Name:      "Carlos",
				Email:     "carlos@doceria.com",
				Role:      "cozinha",
				Active:    true,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := keyring.NewMemoryStore()
	if err := store.SaveAPIBaseURL(srv.URL); err != nil {
		t.Fatalf("SaveAPIBaseURL error: %v", err)
	}

	client, err := NewSessionClient(store)
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	if _, restoreErr := client.RestoreSession(context.Background()); !errors.Is(restoreErr, ErrNoSession) {
		t.Fatalf("expected ErrNoSession when keyring empty, got %v", restoreErr)
	}

	if saveErr := store.SaveTokens(keyring.Tokens{RefreshToken: "only-refresh"}); saveErr != nil {
		t.Fatalf("SaveTokens error: %v", saveErr)
	}
	user, err := client.RestoreSession(context.Background())
	if err != nil {
		t.Fatalf("RestoreSession() with refresh token only failed: %v", err)
	}
	if user.Role != "cozinha" {
		t.Fatalf("got role %q, want cozinha", user.Role)
	}
}
