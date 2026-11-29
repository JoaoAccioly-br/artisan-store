package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
)

// AdminStreamOrders abre um stream SSE contínuo com eventos de pedidos e alertas de estoque.
func (s *Server) AdminStreamOrders(ctx context.Context, _ oapi.AdminStreamOrdersRequestObject) (oapi.AdminStreamOrdersResponseObject, error) {
	if s.realtime == nil {
		return nil, domain.NewServiceUnavailableError("Stream de eventos em tempo real não configurado", nil)
	}

	eventsCh, err := s.realtime.Subscribe(ctx)
	if err != nil {
		return nil, domain.NewServiceUnavailableError("Serviço de eventos em tempo real indisponível", err)
	}

	return sseOrdersStreamResponse{
		ctx:               ctx,
		eventsCh:          eventsCh,
		heartbeatInterval: s.sseHeartbeatInterval,
		log:               s.log,
	}, nil
}

type sseOrdersStreamResponse struct {
	ctx               context.Context
	eventsCh          <-chan realtime.Event
	heartbeatInterval time.Duration
	log               *slog.Logger
}

// VisitAdminStreamOrdersResponse escreve cabeçalhos SSE, remove deadline de escrita e transmite eventos com heartbeat.
func (r sseOrdersStreamResponse) VisitAdminStreamOrdersResponse(w http.ResponseWriter) error {
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) && r.log != nil {
		r.log.Warn("failed to clear write deadline for sse stream", slog.String("error", err.Error()))
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	if err := realtime.WriteRetry(w, realtime.DefaultRetryInterval); err != nil {
		return nil
	}
	if err := realtime.WriteHeartbeat(w, realtime.DefaultHeartbeatComment); err != nil {
		return nil
	}
	if err := flushSSE(rc); err != nil {
		return nil
	}

	interval := r.heartbeatInterval
	if interval <= 0 {
		interval = defaultSSEHeartbeatInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return nil
		case ev, ok := <-r.eventsCh:
			if !ok {
				return nil
			}
			if err := realtime.WriteEvent(w, ev); err != nil {
				return nil
			}
			if err := flushSSE(rc); err != nil {
				return nil
			}
			ticker.Reset(interval)
		case <-ticker.C:
			if err := realtime.WriteHeartbeat(w, realtime.DefaultHeartbeatComment); err != nil {
				return nil
			}
			if err := flushSSE(rc); err != nil {
				return nil
			}
		}
	}
}

func flushSSE(rc *http.ResponseController) error {
	err := rc.Flush()
	if errors.Is(err, http.ErrNotSupported) {
		return nil
	}
	return err
}
