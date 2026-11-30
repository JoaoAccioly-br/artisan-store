package sse

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joao-accioly/artisan-store/desktop/internal/apiclient"
	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
)

type emittedEvent struct {
	name string
	data []any
}

type recordingEmitter struct {
	mu     sync.Mutex
	events []emittedEvent
	notify chan emittedEvent
}

func newRecordingEmitter() *recordingEmitter {
	return &recordingEmitter{
		notify: make(chan emittedEvent, 64),
	}
}

func (e *recordingEmitter) Emit(eventName string, data ...any) {
	ev := emittedEvent{name: eventName, data: data}
	e.mu.Lock()
	e.events = append(e.events, ev)
	e.mu.Unlock()
	select {
	case e.notify <- ev:
	default:
	}
}

func (e *recordingEmitter) waitFor(t *testing.T, timeout time.Duration, pred func(emittedEvent) bool) emittedEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case ev := <-e.notify:
			if pred(ev) {
				return ev
			}
		case <-deadline:
			e.mu.Lock()
			defer e.mu.Unlock()
			t.Fatalf("timed out waiting for SSE event; recorded %d events: %+v", len(e.events), e.events)
			return emittedEvent{}
		}
	}
}

func (e *recordingEmitter) snapshot() []emittedEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]emittedEvent, len(e.events))
	copy(out, e.events)
	return out
}

type stubTokenProvider struct {
	mu           sync.Mutex
	baseURL      string
	accessToken  string
	refreshToken string
	refreshErr   error
	refreshCalls atomic.Int32
}

func (p *stubTokenProvider) CurrentAccessToken() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.accessToken
}

func (p *stubTokenProvider) RefreshAccessToken(_ context.Context, _ string) (string, error) {
	p.refreshCalls.Add(1)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.refreshErr != nil {
		return "", p.refreshErr
	}
	p.accessToken = p.refreshToken
	return p.accessToken, nil
}

func (p *stubTokenProvider) GetAPIBaseURL() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.baseURL
}

func TestBridge_StreamsAllEventsAndIgnoresKeepalive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/admin/orders/stream" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer valid-jwt" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("ResponseWriter does not implement http.Flusher")
		}

		frames := []string{
			"retry: 50\n\n",
			": keepalive\n\n",
			"id: evt-1\nevent: order.created\ndata: {\"order_number\":1001,\"total_cents\":4500}\n\n",
			": keepalive\n\n",
			"id: evt-2\nevent: order.updated\ndata: {\"order_number\":1001,\"status\":\"confirmado\"}\n\n",
			"id: evt-3\nevent: order.expired\ndata: {\"order_number\":1002,\"status\":\"cancelado\"}\n\n",
			"id: evt-4\nevent: stock.low\ndata: {\"alerts\":[{\"name\":\"Brigadeiro\"}]}\n\n",
		}
		for _, frame := range frames {
			_, _ = fmt.Fprint(w, frame)
			flusher.Flush()
		}

		// Keep stream open until client cancels via Stop().
		<-r.Context().Done()
	}))
	defer srv.Close()

	emitter := newRecordingEmitter()
	provider := &stubTokenProvider{
		baseURL:     srv.URL,
		accessToken: "valid-jwt",
	}

	var onEventMu sync.Mutex
	var callbackEvents []string
	bridge := NewBridge(provider, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     50 * time.Millisecond,
		JitterFn:       func(d time.Duration) time.Duration { return d },
		OnEvent: func(wailsEvent string, _ any) {
			onEventMu.Lock()
			callbackEvents = append(callbackEvents, wailsEvent)
			onEventMu.Unlock()
		},
	})

	bridge.Start(context.Background())
	defer bridge.Stop()

	emitter.waitFor(t, 2*time.Second, func(ev emittedEvent) bool {
		return ev.name == "stock:low"
	})

	recorded := emitter.snapshot()
	var gotOrderCreated, gotOrderUpdated, gotOrderExpired, gotStockLow, gotConnected bool
	for _, ev := range recorded {
		switch ev.name {
		case "sse:status":
			if st, ok := ev.data[0].(StatusPayload); ok && st.Status == StatusConnected {
				gotConnected = true
			}
		case "order:created":
			gotOrderCreated = true
			m, ok := ev.data[0].(map[string]any)
			if !ok || m["order_number"] != float64(1001) {
				t.Fatalf("unexpected order:created payload: %+v", ev.data)
			}
		case "order:updated":
			gotOrderUpdated = true
		case "order:expired":
			gotOrderExpired = true
		case "stock:low":
			gotStockLow = true
		default:
			t.Fatalf("unexpected emitted event %q (keepalive should be ignored)", ev.name)
		}
	}

	if !gotConnected || !gotOrderCreated || !gotOrderUpdated || !gotOrderExpired || !gotStockLow {
		t.Fatalf("missing expected events: connected=%v created=%v updated=%v expired=%v stock=%v",
			gotConnected, gotOrderCreated, gotOrderUpdated, gotOrderExpired, gotStockLow)
	}

	onEventMu.Lock()
	if len(callbackEvents) != 4 {
		t.Fatalf("expected 4 OnEvent callbacks, got %v", callbackEvents)
	}
	onEventMu.Unlock()

	if st := bridge.Status(); st.Status != StatusConnected {
		t.Fatalf("expected StatusConnected, got %+v", st)
	}
}

func TestBridge_ReconnectSendsLastEventIDAfterDrop(t *testing.T) {
	var connCount atomic.Int32
	seenLastID := make(chan string, 4)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := connCount.Add(1)
		seenLastID <- r.Header.Get("Last-Event-ID")

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher := w.(http.Flusher)

		if n == 1 {
			_, _ = fmt.Fprint(w, "id: evt-42\nevent: order.created\ndata: {\"order_number\":42}\n\n")
			flusher.Flush()
			// Drop connection cleanly (EOF) to trigger reconnect.
			return
		}

		_, _ = fmt.Fprint(w, "id: evt-43\nevent: order.updated\ndata: {\"order_number\":42,\"status\":\"confirmado\"}\n\n")
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	emitter := newRecordingEmitter()
	provider := &stubTokenProvider{
		baseURL:     srv.URL,
		accessToken: "jwt-ok",
	}
	bridge := NewBridge(provider, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
		JitterFn:       func(d time.Duration) time.Duration { return d },
	})

	bridge.Start(context.Background())
	defer bridge.Stop()

	emitter.waitFor(t, 2*time.Second, func(ev emittedEvent) bool {
		return ev.name == "order:updated"
	})

	firstLastID := <-seenLastID
	secondLastID := <-seenLastID
	if firstLastID != "" {
		t.Fatalf("expected empty Last-Event-ID on initial connect, got %q", firstLastID)
	}
	if secondLastID != "evt-42" {
		t.Fatalf("expected Last-Event-ID %q on reconnect, got %q", "evt-42", secondLastID)
	}
}

func TestBridge_401TriggersRefreshAndReconnect(t *testing.T) {
	var seenAuths []string
	var authMu sync.Mutex

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		authMu.Lock()
		seenAuths = append(seenAuths, auth)
		authMu.Unlock()

		if auth == "Bearer expired-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if auth != "Bearer refreshed-token" {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher := w.(http.Flusher)
		_, _ = fmt.Fprint(w, "id: evt-99\nevent: order.created\ndata: {\"order_number\":99}\n\n")
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	emitter := newRecordingEmitter()
	provider := &stubTokenProvider{
		baseURL:      srv.URL,
		accessToken:  "expired-token",
		refreshToken: "refreshed-token",
	}
	bridge := NewBridge(provider, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
		JitterFn:       func(d time.Duration) time.Duration { return d },
	})

	bridge.Start(context.Background())
	defer bridge.Stop()

	emitter.waitFor(t, 2*time.Second, func(ev emittedEvent) bool {
		return ev.name == "order:created"
	})

	if got := provider.refreshCalls.Load(); got != 1 {
		t.Fatalf("expected 1 RefreshAccessToken call on 401, got %d", got)
	}
	authMu.Lock()
	defer authMu.Unlock()
	if len(seenAuths) < 2 || seenAuths[0] != "Bearer expired-token" || seenAuths[1] != "Bearer refreshed-token" {
		t.Fatalf("unexpected Authorization sequence: %v", seenAuths)
	}
}

func TestBridge_401RefreshFailureStopsCleanly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	emitter := newRecordingEmitter()
	provider := &stubTokenProvider{
		baseURL:     srv.URL,
		accessToken: "expired-token",
		refreshErr:  errors.New("refresh expired"),
	}
	bridge := NewBridge(provider, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
	})

	bridge.Start(context.Background())
	ev := emitter.waitFor(t, 2*time.Second, func(ev emittedEvent) bool {
		if ev.name != "sse:status" {
			return false
		}
		st, ok := ev.data[0].(StatusPayload)
		return ok && st.Status == StatusDisconnected && st.Error == "refresh expired"
	})
	_ = ev

	// Stop must return immediately without hanging.
	done := make(chan struct{})
	go func() {
		bridge.Stop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Bridge.Stop() blocked after refresh failure")
	}
}

func TestBridge_StopCancelsActiveStreamCleanly(t *testing.T) {
	serverCanceled := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(serverCanceled)
	}))
	defer srv.Close()

	emitter := newRecordingEmitter()
	provider := &stubTokenProvider{
		baseURL:     srv.URL,
		accessToken: "jwt-ok",
	}
	bridge := NewBridge(provider, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
	})

	bridge.Start(context.Background())
	emitter.waitFor(t, 2*time.Second, func(ev emittedEvent) bool {
		if ev.name != "sse:status" {
			return false
		}
		st, ok := ev.data[0].(StatusPayload)
		return ok && st.Status == StatusConnected
	})

	bridge.Stop()

	select {
	case <-serverCanceled:
	case <-time.After(time.Second):
		t.Fatal("expected active SSE HTTP request to be canceled on Stop()")
	}

	if st := bridge.Status(); st.Status != StatusDisconnected {
		t.Fatalf("expected StatusDisconnected after Stop(), got %+v", st)
	}
	if bridge.IsRunning() {
		t.Fatal("expected IsRunning() == false after Stop()")
	}
}

func TestBridge_401RefreshFailureWithOnSessionExpiredCallingStopDoesNotDeadlock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/admin/orders/stream":
			w.WriteHeader(http.StatusUnauthorized)
		case "/api/v1/admin/auth/refresh":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprint(w, `{"error":{"code":"REFRESH_EXPIRED","message":"Sessão expirada"}}`)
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

	emitter := newRecordingEmitter()
	var bridge *Bridge
	expiredDone := make(chan struct{})

	client, err := apiclient.NewSessionClient(store, apiclient.WithOnSessionExpired(func() {
		// Deliberately call Stop() synchronously inside onSessionExpired (the exact pattern that
		// used to self-deadlock on b.wg.Wait() and s.refreshMu).
		bridge.Stop()
		emitter.Emit("session:expired")
		close(expiredDone)
	}))
	if err != nil {
		t.Fatalf("NewSessionClient error: %v", err)
	}

	bridge = NewBridge(client, emitter, Config{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
	})
	bridge.Start(context.Background())

	select {
	case <-expiredDone:
	case <-time.After(3 * time.Second):
		t.Fatal("deadlock: onSessionExpired calling bridge.Stop() did not finish in time")
	}

	if bridge.IsRunning() {
		t.Fatal("expected bridge.IsRunning() == false after session expiration stop")
	}
	if st := bridge.Status(); st.Status != StatusDisconnected {
		t.Fatalf("expected StatusDisconnected, got %+v", st)
	}
	tokens, err := store.GetTokens()
	if err != nil {
		t.Fatalf("GetTokens() error: %v", err)
	}
	if !tokens.IsEmpty() {
		t.Fatalf("expected cleared keyring tokens, got %+v", tokens)
	}
}
