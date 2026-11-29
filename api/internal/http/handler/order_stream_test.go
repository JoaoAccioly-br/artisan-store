package handler_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
)

type sseTestResponseWriter struct {
	header      http.Header
	statusCode  int
	pw          *io.PipeWriter
	mu          sync.Mutex
	flushed     int
	deadlineSet bool
	lastDead    time.Time
}

func newSSETestResponseWriter() (*sseTestResponseWriter, *io.PipeReader) {
	pr, pw := io.Pipe()
	return &sseTestResponseWriter{
		header: make(http.Header),
		pw:     pw,
	}, pr
}

func (w *sseTestResponseWriter) Header() http.Header {
	return w.header
}

func (w *sseTestResponseWriter) Write(p []byte) (int, error) {
	return w.pw.Write(p)
}

func (w *sseTestResponseWriter) WriteHeader(statusCode int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.statusCode = statusCode
}

func (w *sseTestResponseWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.flushed++
}

func (w *sseTestResponseWriter) SetWriteDeadline(t time.Time) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.deadlineSet = true
	w.lastDead = t
	return nil
}

func (w *sseTestResponseWriter) ClosePipe() error {
	return w.pw.Close()
}

func TestAdminStreamOrders(t *testing.T) {
	t.Run("returns 503 when realtime subscriber is nil or closed", func(t *testing.T) {
		srvNil := handler.NewServer(handler.ServerDeps{})
		_, err := srvNil.AdminStreamOrders(context.Background(), oapi.AdminStreamOrdersRequestObject{})
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeServiceUnavailable, domErr.Code)

		broker := realtime.NewInMemoryBroker()
		require.NoError(t, broker.Close())
		srvClosed := handler.NewServer(handler.ServerDeps{Realtime: broker})
		_, err = srvClosed.AdminStreamOrders(context.Background(), oapi.AdminStreamOrdersRequestObject{})
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeServiceUnavailable, domErr.Code)
	})

	t.Run("streams SSE retry, heartbeats, events and exits cleanly on broker Close", func(t *testing.T) {
		broker := realtime.NewInMemoryBroker(realtime.WithBufferSize(16))
		srv := handler.NewServer(handler.ServerDeps{
			Realtime:             broker,
			SSEHeartbeatInterval: 25 * time.Millisecond,
		})

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		respObj, err := srv.AdminStreamOrders(ctx, oapi.AdminStreamOrdersRequestObject{})
		require.NoError(t, err)

		w, pr := newSSETestResponseWriter()
		defer func() {
			_ = pr.Close()
		}()

		visitDone := make(chan error, 1)
		go func() {
			defer func() {
				_ = w.ClosePipe()
			}()
			visitDone <- respObj.VisitAdminStreamOrdersResponse(w)
		}()

		// Publica um evento após o stream iniciar.
		ev, err := realtime.NewEvent(realtime.EventOrderCreated, map[string]any{"order_number": 77})
		require.NoError(t, err)
		require.NoError(t, broker.Publish(context.Background(), ev))

		var collected strings.Builder
		readDone := make(chan struct{})
		go func() {
			defer close(readDone)
			scanner := bufio.NewScanner(pr)
			for scanner.Scan() {
				collected.WriteString(scanner.Text())
				collected.WriteByte('\n')
			}
		}()

		// Aguarda tempo suficiente para receber ao menos um heartbeat periódico além do inicial.
		time.Sleep(70 * time.Millisecond)
		require.NoError(t, broker.Close())

		select {
		case visitErr := <-visitDone:
			require.NoError(t, visitErr)
		case <-time.After(time.Second):
			t.Fatal("stream did not exit on broker Close")
		}
		<-readDone

		out := collected.String()
		assert.Equal(t, "text/event-stream; charset=utf-8", w.Header().Get("Content-Type"))
		assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
		assert.Equal(t, "keep-alive", w.Header().Get("Connection"))
		assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))

		w.mu.Lock()
		assert.Equal(t, http.StatusOK, w.statusCode)
		assert.True(t, w.deadlineSet)
		assert.True(t, w.lastDead.IsZero())
		assert.GreaterOrEqual(t, w.flushed, 2)
		w.mu.Unlock()

		assert.Contains(t, out, "retry: 3000")
		assert.Contains(t, out, ": keepalive")
		assert.Contains(t, out, "event: order.created")
		assert.Contains(t, out, `"order_number":77`)
	})

	t.Run("exits cleanly on request context cancellation", func(t *testing.T) {
		broker := realtime.NewInMemoryBroker()
		defer func() {
			require.NoError(t, broker.Close())
		}()

		srv := handler.NewServer(handler.ServerDeps{
			Realtime:             broker,
			SSEHeartbeatInterval: time.Second,
		})

		ctx, cancel := context.WithCancel(context.Background())
		respObj, err := srv.AdminStreamOrders(ctx, oapi.AdminStreamOrdersRequestObject{})
		require.NoError(t, err)

		rec := httptest.NewRecorder()
		done := make(chan error, 1)
		go func() {
			done <- respObj.VisitAdminStreamOrdersResponse(rec)
		}()

		time.Sleep(20 * time.Millisecond)
		cancel()

		select {
		case visitErr := <-done:
			require.NoError(t, visitErr)
		case <-time.After(time.Second):
			t.Fatal("stream did not exit on context cancellation")
		}
	})
}
