package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

// OrderEventType identifica os tipos de eventos em tempo real emitidos pelo domínio de pedidos.
type OrderEventType string

// Eventos SSE suportados para o painel da loja.
const (
	OrderEventCreated  OrderEventType = "order.created"
	OrderEventUpdated  OrderEventType = "order.updated"
	OrderEventExpired  OrderEventType = "order.expired"
	OrderEventStockLow OrderEventType = "stock.low"
)

// OrderCreatedEvent representa o payload emitido quando um novo pedido é criado.
type OrderCreatedEvent struct {
	OrderID       uuid.UUID            `json:"order_id"`
	OrderNumber   int64                `json:"order_number"`
	Origin        domain.OrderOrigin   `json:"origin"`
	Type          domain.OrderType     `json:"type"`
	Status        domain.OrderStatus   `json:"status"`
	PaymentMethod domain.PaymentMethod `json:"payment_method"`
	PaymentStatus domain.PaymentStatus `json:"payment_status"`
	TotalCents    int64                `json:"total_cents"`
	CustomerName  string               `json:"customer_name"`
	ItemsCount    int                  `json:"items_count"`
	ScheduledFor  *time.Time           `json:"scheduled_for,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
}

// OrderUpdatedEvent representa o payload emitido quando o status ou pagamento de um pedido muda.
type OrderUpdatedEvent struct {
	OrderID        uuid.UUID            `json:"order_id"`
	OrderNumber    int64                `json:"order_number"`
	PreviousStatus domain.OrderStatus   `json:"previous_status"`
	Status         domain.OrderStatus   `json:"status"`
	PaymentStatus  domain.PaymentStatus `json:"payment_status"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

// OrderExpiredEvent representa o payload emitido quando uma reserva Pix vence automaticamente.
type OrderExpiredEvent struct {
	OrderID       uuid.UUID            `json:"order_id"`
	OrderNumber   int64                `json:"order_number"`
	Status        domain.OrderStatus   `json:"status"`
	PaymentStatus domain.PaymentStatus `json:"payment_status"`
	ExpiredAt     time.Time            `json:"expired_at"`
}

// StockLowEvent representa o payload emitido quando o estoque disponível cai para o mínimo ou abaixo dele.
type StockLowEvent struct {
	OrderID *uuid.UUID          `json:"order_id,omitempty"`
	Alerts  []domain.StockAlert `json:"alerts"`
}

// OrderEventPublisher publica eventos de pedidos e alertas de estoque após commits transacionais.
type OrderEventPublisher interface {
	PublishOrderCreated(ctx context.Context, event OrderCreatedEvent)
	PublishOrderUpdated(ctx context.Context, event OrderUpdatedEvent)
	PublishOrderExpired(ctx context.Context, event OrderExpiredEvent)
	PublishStockLow(ctx context.Context, event StockLowEvent)
}

type noopOrderEventPublisher struct{}

func (noopOrderEventPublisher) PublishOrderCreated(context.Context, OrderCreatedEvent) {}
func (noopOrderEventPublisher) PublishOrderUpdated(context.Context, OrderUpdatedEvent) {}
func (noopOrderEventPublisher) PublishOrderExpired(context.Context, OrderExpiredEvent) {}
func (noopOrderEventPublisher) PublishStockLow(context.Context, StockLowEvent)         {}
