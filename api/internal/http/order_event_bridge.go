package http

import (
	"context"
	"log/slog"

	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// OrderEventMetrics define os contadores de domínio atualizados quando eventos de pedido são emitidos.
type OrderEventMetrics interface {
	IncOrderCreated(origin string)
	IncOrderStatusUpdated(status string)
	IncReservationExpired()
	IncStockLowAlert(targetType string)
}

// OrderEventBridge adapta eventos emitidos por OrderService e ReservationWorker para o barramento realtime.
type OrderEventBridge struct {
	pub     realtime.Publisher
	log     *slog.Logger
	metrics OrderEventMetrics
}

var _ service.OrderEventPublisher = (*OrderEventBridge)(nil)

// NewOrderEventBridge cria uma ponte entre service.OrderEventPublisher e realtime.Publisher.
func NewOrderEventBridge(pub realtime.Publisher, log *slog.Logger, metrics ...OrderEventMetrics) *OrderEventBridge {
	var m OrderEventMetrics
	if len(metrics) > 0 {
		m = metrics[0]
	}
	return &OrderEventBridge{
		pub:     pub,
		log:     log,
		metrics: m,
	}
}

// PublishOrderCreated encaminha o evento de pedido criado ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderCreated(ctx context.Context, event service.OrderCreatedEvent) {
	if b != nil && b.metrics != nil {
		b.metrics.IncOrderCreated(string(event.Origin))
	}
	b.publish(ctx, realtime.EventOrderCreated, event)
}

// PublishOrderUpdated encaminha o evento de atualização de pedido ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderUpdated(ctx context.Context, event service.OrderUpdatedEvent) {
	if b != nil && b.metrics != nil {
		b.metrics.IncOrderStatusUpdated(string(event.Status))
	}
	b.publish(ctx, realtime.EventOrderUpdated, event)
}

// PublishOrderExpired encaminha o evento de expiração de reserva Pix ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderExpired(ctx context.Context, event service.OrderExpiredEvent) {
	if b != nil && b.metrics != nil {
		b.metrics.IncReservationExpired()
	}
	b.publish(ctx, realtime.EventOrderExpired, event)
}

// PublishStockLow encaminha o alerta de estoque mínimo ao barramento em tempo real.
func (b *OrderEventBridge) PublishStockLow(ctx context.Context, event service.StockLowEvent) {
	if b != nil && b.metrics != nil {
		for _, alert := range event.Alerts {
			b.metrics.IncStockLowAlert(string(alert.TargetType))
		}
	}
	b.publish(ctx, realtime.EventStockLow, event)
}

func (b *OrderEventBridge) publish(ctx context.Context, eventType realtime.EventType, payload any) {
	if b == nil || b.pub == nil {
		return
	}

	ev, err := realtime.NewEvent(eventType, payload)
	if err != nil {
		if b.log != nil {
			b.log.Warn("failed to encode realtime order event",
				slog.String("event_type", string(eventType)),
				slog.String("error", err.Error()),
			)
		}
		return
	}

	if err := b.pub.Publish(ctx, ev); err != nil && b.log != nil {
		b.log.Warn("failed to publish realtime order event",
			slog.String("event_type", string(eventType)),
			slog.String("event_id", ev.ID),
			slog.String("error", err.Error()),
		)
	}
}
