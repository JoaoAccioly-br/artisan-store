package http

import (
	"context"
	"log/slog"

	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// OrderEventBridge adapta eventos emitidos por OrderService e ReservationWorker para o barramento realtime.
type OrderEventBridge struct {
	pub realtime.Publisher
	log *slog.Logger
}

var _ service.OrderEventPublisher = (*OrderEventBridge)(nil)

// NewOrderEventBridge cria uma ponte entre service.OrderEventPublisher e realtime.Publisher.
func NewOrderEventBridge(pub realtime.Publisher, log *slog.Logger) *OrderEventBridge {
	return &OrderEventBridge{
		pub: pub,
		log: log,
	}
}

// PublishOrderCreated encaminha o evento de pedido criado ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderCreated(ctx context.Context, event service.OrderCreatedEvent) {
	b.publish(ctx, realtime.EventOrderCreated, event)
}

// PublishOrderUpdated encaminha o evento de atualização de pedido ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderUpdated(ctx context.Context, event service.OrderUpdatedEvent) {
	b.publish(ctx, realtime.EventOrderUpdated, event)
}

// PublishOrderExpired encaminha o evento de expiração de reserva Pix ao barramento em tempo real.
func (b *OrderEventBridge) PublishOrderExpired(ctx context.Context, event service.OrderExpiredEvent) {
	b.publish(ctx, realtime.EventOrderExpired, event)
}

// PublishStockLow encaminha o alerta de estoque mínimo ao barramento em tempo real.
func (b *OrderEventBridge) PublishStockLow(ctx context.Context, event service.StockLowEvent) {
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
