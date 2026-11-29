package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	apphttp "github.com/joao-accioly/artisan-store/api/internal/http"
	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

func TestOrderEventBridge(t *testing.T) {
	t.Run("nil publisher does not panic", func(t *testing.T) {
		bridge := apphttp.NewOrderEventBridge(nil, nil)
		bridge.PublishOrderCreated(context.Background(), service.OrderCreatedEvent{OrderNumber: 1})
		bridge.PublishOrderUpdated(context.Background(), service.OrderUpdatedEvent{OrderNumber: 1})
		bridge.PublishOrderExpired(context.Background(), service.OrderExpiredEvent{OrderNumber: 1})
		bridge.PublishStockLow(context.Background(), service.StockLowEvent{})
	})

	t.Run("forwards all order and stock events to realtime broker", func(t *testing.T) {
		var logBuf bytes.Buffer
		log := logger.NewWithWriter(&logBuf, "development", "warn")
		broker := realtime.NewInMemoryBroker(realtime.WithBufferSize(16), realtime.WithLogger(log))
		defer func() {
			require.NoError(t, broker.Close())
		}()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		ch, err := broker.Subscribe(ctx)
		require.NoError(t, err)

		bridge := apphttp.NewOrderEventBridge(broker, log)
		orderID := uuid.New()
		now := time.Now().UTC()

		bridge.PublishOrderCreated(ctx, service.OrderCreatedEvent{
			OrderID:       orderID,
			OrderNumber:   101,
			Origin:        domain.OrderOriginWeb,
			Type:          domain.OrderTypeDelivery,
			Status:        domain.OrderStatusNew,
			PaymentMethod: domain.PaymentMethodPixOnline,
			PaymentStatus: domain.PaymentStatusPending,
			TotalCents:    5500,
			CustomerName:  "Ana",
			ItemsCount:    2,
			CreatedAt:     now,
		})
		bridge.PublishOrderUpdated(ctx, service.OrderUpdatedEvent{
			OrderID:        orderID,
			OrderNumber:    101,
			PreviousStatus: domain.OrderStatusNew,
			Status:         domain.OrderStatusConfirmed,
			PaymentStatus:  domain.PaymentStatusPaid,
			UpdatedAt:      now,
		})
		bridge.PublishOrderExpired(ctx, service.OrderExpiredEvent{
			OrderID:       orderID,
			OrderNumber:   101,
			Status:        domain.OrderStatusCancelled,
			PaymentStatus: domain.PaymentStatusExpired,
			ExpiredAt:     now,
		})
		bridge.PublishStockLow(ctx, service.StockLowEvent{
			OrderID: &orderID,
			Alerts: []domain.StockAlert{
				{
					TargetType: domain.StockTargetProductVariant,
					TargetID:   uuid.New(),
					Name:       "Brigadeiro",
					Unit:       "un",
					Available:  2,
					MinStock:   5,
				},
			},
		})

		expectedTypes := []realtime.EventType{
			realtime.EventOrderCreated,
			realtime.EventOrderUpdated,
			realtime.EventOrderExpired,
			realtime.EventStockLow,
		}
		for _, expected := range expectedTypes {
			select {
			case ev := <-ch:
				assert.Equal(t, expected, ev.Type)
				assert.NotEmpty(t, ev.ID)
				assert.True(t, json.Valid(ev.Data))
			case <-time.After(time.Second):
				t.Fatalf("timed out waiting for event %s", expected)
			}
		}

		// Publicação após Close() deve registrar warn sem causar panic.
		require.NoError(t, broker.Close())
		bridge.PublishOrderUpdated(context.Background(), service.OrderUpdatedEvent{OrderID: orderID})
		assert.Contains(t, logBuf.String(), "failed to publish realtime order event")
	})
}
