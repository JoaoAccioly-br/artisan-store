package sse

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// StatusConnected indica stream SSE ativo e recebendo eventos/heartbeats.
	StatusConnected = "connected"
	// StatusReconnecting indica que a ponte SSE perdeu a conexão e aguarda backoff.
	StatusReconnecting = "reconnecting"
	// StatusDisconnected indica stream SSE encerrado ou sem sessão válida.
	StatusDisconnected = "disconnected"

	defaultInitialBackoff = 1 * time.Second
	defaultMaxBackoff     = 30 * time.Second
)

// EventEmitter abstrai o envio de eventos para a interface Vue (ex.: runtime.EventsEmit).
type EventEmitter interface {
	Emit(eventName string, data ...any)
}

// TokenProvider fornece o token JWT atual, renovação em 401 e URL base da API.
type TokenProvider interface {
	CurrentAccessToken() string
	RefreshAccessToken(ctx context.Context, failedToken string) (string, error)
	GetAPIBaseURL() string
}

// StatusPayload descreve o estado atual da conexão SSE enviado no evento `sse:status`.
type StatusPayload struct {
	Status  string `json:"status"`
	Attempt int    `json:"attempt"`
	Error   string `json:"error,omitempty"`
}

// Config ajusta cliente HTTP, tempos de backoff e callbacks opcionais da ponte SSE.
type Config struct {
	HTTPClient     *http.Client
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	JitterFn       func(d time.Duration) time.Duration
	OnEvent        func(wailsEvent string, payload any)
}

// Bridge mantém a conexão SSE autenticada com `/api/v1/admin/orders/stream`
// e repassa os eventos para o frontend via EventEmitter.
type Bridge struct {
	tokens  TokenProvider
	emitter EventEmitter
	cfg     Config

	mu          sync.Mutex
	running     bool
	status      StatusPayload
	lastEventID string
	cancelLoop  context.CancelFunc
	cancelConn  context.CancelFunc
	wg          sync.WaitGroup
}

// NewBridge cria uma nova ponte SSE pronta para ser iniciada após autenticação.
func NewBridge(tokens TokenProvider, emitter EventEmitter, cfg Config) *Bridge {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}
	if cfg.InitialBackoff <= 0 {
		cfg.InitialBackoff = defaultInitialBackoff
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = defaultMaxBackoff
	}
	if cfg.MaxBackoff < cfg.InitialBackoff {
		cfg.MaxBackoff = cfg.InitialBackoff
	}
	if cfg.JitterFn == nil {
		cfg.JitterFn = defaultJitter
	}

	return &Bridge{
		tokens:  tokens,
		emitter: emitter,
		cfg:     cfg,
		status:  StatusPayload{Status: StatusDisconnected},
	}
}

// Start inicia o loop da ponte SSE em background, parando qualquer execução anterior.
func (b *Bridge) Start(ctx context.Context) {
	b.Stop()

	loopCtx, cancel := context.WithCancel(ctx)

	b.mu.Lock()
	b.running = true
	b.cancelLoop = cancel
	b.mu.Unlock()

	b.wg.Add(1)
	go b.runLoop(loopCtx)
}

// Stop encerra a conexão SSE ativa e aguarda o término completo da goroutine de leitura.
func (b *Bridge) Stop() {
	b.mu.Lock()
	cancelLoop := b.cancelLoop
	cancelConn := b.cancelConn
	b.cancelLoop = nil
	b.cancelConn = nil
	b.running = false
	b.mu.Unlock()

	if cancelConn != nil {
		cancelConn()
	}
	if cancelLoop != nil {
		cancelLoop()
	}

	b.wg.Wait()
	b.setStatus(StatusPayload{Status: StatusDisconnected})
}

// Reconnect força a reabertura imediata da conexão SSE ativa sem perder o Last-Event-ID.
func (b *Bridge) Reconnect() {
	b.mu.Lock()
	cancelConn := b.cancelConn
	running := b.running
	b.mu.Unlock()

	if running && cancelConn != nil {
		cancelConn()
	}
}

// Status retorna o último estado conhecido da conexão SSE.
func (b *Bridge) Status() StatusPayload {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.status
}

// IsRunning informa se o loop da ponte SSE está ativo em execução.
func (b *Bridge) IsRunning() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.running
}

func (b *Bridge) setStatus(status StatusPayload) {
	b.mu.Lock()
	b.status = status
	b.mu.Unlock()

	if b.emitter != nil {
		b.emitter.Emit("sse:status", status)
	}
}

func (b *Bridge) runLoop(loopCtx context.Context) {
	defer func() {
		b.mu.Lock()
		b.running = false
		b.mu.Unlock()
		b.wg.Done()
	}()

	backoff := b.cfg.InitialBackoff
	attempt := 0

	for {
		if loopCtx.Err() != nil {
			return
		}

		token := strings.TrimSpace(b.tokens.CurrentAccessToken())
		if token == "" {
			refreshed, err := b.refreshToken(loopCtx, "")
			if err != nil {
				if loopCtx.Err() != nil {
					return
				}
				b.setStatus(StatusPayload{Status: StatusDisconnected, Attempt: attempt, Error: err.Error()})
				return
			}
			token = refreshed
		}

		connCtx, cancelConn := context.WithCancel(loopCtx)
		b.mu.Lock()
		b.cancelConn = cancelConn
		b.mu.Unlock()

		connectedOnce, unauthorized, serverRetry, err := b.consumeStream(connCtx, token)
		cancelConn()

		b.mu.Lock()
		b.cancelConn = nil
		b.mu.Unlock()

		if loopCtx.Err() != nil {
			return
		}

		if unauthorized {
			if _, refreshErr := b.refreshToken(loopCtx, token); refreshErr != nil {
				if loopCtx.Err() != nil {
					return
				}
				b.setStatus(StatusPayload{Status: StatusDisconnected, Attempt: attempt, Error: refreshErr.Error()})
				return
			}
			attempt = 0
			backoff = b.cfg.InitialBackoff
			b.setStatus(StatusPayload{Status: StatusReconnecting, Attempt: 1, Error: "renovando credenciais"})
			continue
		}

		if connectedOnce {
			attempt = 0
			backoff = b.cfg.InitialBackoff
		}
		attempt++

		errMsg := ""
		if err != nil {
			errMsg = err.Error()
		}
		b.setStatus(StatusPayload{
			Status:  StatusReconnecting,
			Attempt: attempt,
			Error:   errMsg,
		})

		var wait time.Duration
		if serverRetry > 0 {
			wait = serverRetry
		} else {
			wait = b.cfg.JitterFn(backoff)
			backoff *= 2
			if backoff > b.cfg.MaxBackoff {
				backoff = b.cfg.MaxBackoff
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-loopCtx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

type refreshResult struct {
	token string
	err   error
}

func (b *Bridge) refreshToken(loopCtx context.Context, failedToken string) (string, error) {
	ch := make(chan refreshResult, 1)
	go func() {
		tok, err := b.tokens.RefreshAccessToken(loopCtx, failedToken)
		ch <- refreshResult{token: tok, err: err}
	}()

	select {
	case res := <-ch:
		return res.token, res.err
	case <-loopCtx.Done():
		return "", loopCtx.Err()
	}
}

func (b *Bridge) consumeStream(ctx context.Context, token string) (connectedOnce bool, unauthorized bool, retryAfter time.Duration, err error) {
	baseURL := strings.TrimRight(strings.TrimSpace(b.tokens.GetAPIBaseURL()), "/")
	streamURL := baseURL + "/api/v1/admin/orders/stream"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return false, false, 0, fmt.Errorf("create sse request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Authorization", "Bearer "+token)

	b.mu.Lock()
	lastID := b.lastEventID
	b.mu.Unlock()
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}

	resp, err := b.cfg.HTTPClient.Do(req)
	if err != nil {
		return false, false, 0, fmt.Errorf("connect sse stream: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			return
		}
	}()

	if resp.StatusCode == http.StatusUnauthorized {
		return false, true, 0, errors.New("sse unauthorized")
	}
	if resp.StatusCode != http.StatusOK {
		return false, false, 0, fmt.Errorf("unexpected sse status %d", resp.StatusCode)
	}

	b.setStatus(StatusPayload{Status: StatusConnected, Attempt: 0})
	connectedOnce = true

	reader := bufio.NewReader(resp.Body)
	var (
		eventName string
		eventID   string
		dataLines []string
		hasID     bool
	)

	dispatch := func() {
		if len(dataLines) == 0 && eventName == "" {
			if hasID {
				b.mu.Lock()
				b.lastEventID = eventID
				b.mu.Unlock()
			}
			eventName = ""
			eventID = ""
			hasID = false
			return
		}

		if hasID {
			b.mu.Lock()
			b.lastEventID = eventID
			b.mu.Unlock()
		}

		rawData := strings.Join(dataLines, "\n")
		b.emitSSEEvent(eventName, rawData)

		eventName = ""
		eventID = ""
		hasID = false
		dataLines = nil
	}

	for {
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case line == "":
				dispatch()
			case strings.HasPrefix(line, ":"):
				// Comentário SSE (ex.: ": keepalive"); apenas mantém conexão viva.
			default:
				field, value, found := strings.Cut(line, ":")
				if found && strings.HasPrefix(value, " ") {
					value = value[1:]
				}
				switch field {
				case "event":
					eventName = value
				case "data":
					dataLines = append(dataLines, value)
				case "id":
					if !strings.ContainsRune(value, '\x00') {
						eventID = value
						hasID = true
					}
				case "retry":
					if ms, convErr := strconv.Atoi(strings.TrimSpace(value)); convErr == nil && ms >= 0 {
						retryAfter = time.Duration(ms) * time.Millisecond
					}
				}
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				if len(dataLines) > 0 || eventName != "" {
					dispatch()
				}
				return connectedOnce, false, retryAfter, errors.New("sse stream closed")
			}
			return connectedOnce, false, retryAfter, fmt.Errorf("read sse stream: %w", readErr)
		}
	}
}

func (b *Bridge) emitSSEEvent(apiEventName, rawData string) {
	wailsEvent := mapSSEEventName(apiEventName)
	if wailsEvent == "" {
		return
	}

	var payload any
	if strings.TrimSpace(rawData) != "" {
		var decoded any
		if err := json.Unmarshal([]byte(rawData), &decoded); err == nil {
			payload = decoded
		} else {
			payload = rawData
		}
	}

	if b.emitter != nil {
		b.emitter.Emit(wailsEvent, payload)
	}
	if b.cfg.OnEvent != nil {
		b.cfg.OnEvent(wailsEvent, payload)
	}
}

func mapSSEEventName(apiEvent string) string {
	switch strings.TrimSpace(apiEvent) {
	case "order.created":
		return "order:created"
	case "order.updated":
		return "order:updated"
	case "order.expired":
		return "order:expired"
	case "stock.low":
		return "stock:low"
	default:
		return strings.TrimSpace(apiEvent)
	}
}

func defaultJitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	// Aplica jitter entre 75% e 125% do intervalo base.
	quarter := d / 4
	if quarter <= 0 {
		return d
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(quarter*2)+1))
	if err != nil {
		return d
	}
	return d - quarter + time.Duration(n.Int64())
}
