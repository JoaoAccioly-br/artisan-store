package realtime_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/platform/logger"
	"github.com/joao-accioly/artisan-store/api/internal/realtime"
)

func TestEventTypeAndNewEvent(t *testing.T) {
	validTypes := []realtime.EventType{
		realtime.EventOrderCreated,
		realtime.EventOrderUpdated,
		realtime.EventOrderExpired,
		realtime.EventStockLow,
	}

	for _, et := range validTypes {
		t.Run("valid_"+string(et), func(t *testing.T) {
			assert.True(t, et.IsValid())
			parsed, err := realtime.ParseEventType(" " + string(et) + " ")
			require.NoError(t, err)
			assert.Equal(t, et, parsed)

			ev, err := realtime.NewEvent(et, map[string]any{"order_number": 42})
			require.NoError(t, err)

			uid, err := uuid.Parse(ev.ID)
			require.NoError(t, err)
			assert.Equal(t, uuid.Version(7), uid.Version())
			assert.Equal(t, et, ev.Type)
			assert.Equal(t, time.UTC, ev.OccurredAt.Location())
			assert.JSONEq(t, `{"order_number":42}`, string(ev.Data))
		})
	}

	t.Run("invalid event type rejected", func(t *testing.T) {
		assert.False(t, realtime.EventType("order.deleted").IsValid())
		_, err := realtime.ParseEventType("order.deleted")
		require.ErrorIs(t, err, realtime.ErrInvalidEventType)

		_, err = realtime.NewEvent(realtime.EventType("unknown"), nil)
		require.ErrorIs(t, err, realtime.ErrInvalidEventType)
	})

	t.Run("nil payload and raw json compaction", func(t *testing.T) {
		evNil, err := realtime.NewEvent(realtime.EventStockLow, nil)
		require.NoError(t, err)
		assert.Equal(t, json.RawMessage("{}"), evNil.Data)

		evRaw, err := realtime.NewEvent(realtime.EventOrderUpdated, json.RawMessage("{\n  \"status\": \"confirmado\"\n}"))
		require.NoError(t, err)
		assert.Equal(t, json.RawMessage(`{"status":"confirmado"}`), evRaw.Data)
	})
}

func TestSSEFormatting(t *testing.T) {
	t.Run("formats event with id, type and compact json data", func(t *testing.T) {
		ev := realtime.Event{
			ID:   "01950000-0000-7000-8000-000000000001",
			Type: realtime.EventOrderCreated,
			Data: json.RawMessage("{\n  \"order_number\": 10,\n  \"total_cents\": 4500\n}"),
		}

		var buf bytes.Buffer
		require.NoError(t, realtime.WriteEvent(&buf, ev))

		expected := "id: 01950000-0000-7000-8000-000000000001\n" +
			"event: order.created\n" +
			"data: {\"order_number\":10,\"total_cents\":4500}\n\n"
		assert.Equal(t, expected, buf.String())
	})

	t.Run("sanitizes newlines in id and rejects invalid type", func(t *testing.T) {
		ev := realtime.Event{
			ID:   "abc\r\nevent: injected",
			Type: realtime.EventOrderExpired,
			Data: json.RawMessage(`{"expired":true}`),
		}

		formatted, err := realtime.FormatEvent(ev)
		require.NoError(t, err)
		assert.Equal(t, "id: abcevent: injected\nevent: order.expired\ndata: {\"expired\":true}\n\n", string(formatted))

		_, err = realtime.FormatEvent(realtime.Event{Type: realtime.EventType("invalid")})
		require.ErrorIs(t, err, realtime.ErrInvalidEventType)
	})

	t.Run("formats retry directive", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, realtime.WriteRetry(&buf, 3*time.Second))
		assert.Equal(t, "retry: 3000\n\n", buf.String())

		assert.Equal(t, "retry: 0\n\n", string(realtime.FormatRetry(-5*time.Second)))
	})

	t.Run("formats heartbeat comment safely", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, realtime.WriteHeartbeat(&buf, ""))
		assert.Equal(t, ": keepalive\n\n", buf.String())

		assert.Equal(t, ": pingpong\n\n", string(realtime.FormatHeartbeat("ping\r\npong")))
	})
}

func TestInMemoryBroker_FanOutAndContextCleanup(t *testing.T) {
	broker := realtime.NewInMemoryBroker(realtime.WithBufferSize(8))
	defer func() {
		require.NoError(t, broker.Close())
	}()

	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()

	ch1, err := broker.Subscribe(ctx1)
	require.NoError(t, err)
	ch2, err := broker.Subscribe(ctx2)
	require.NoError(t, err)
	assert.Equal(t, 2, broker.SubscriberCount())

	ev1, err := realtime.NewEvent(realtime.EventOrderCreated, map[string]any{"order_number": 1})
	require.NoError(t, err)
	require.NoError(t, broker.Publish(context.Background(), ev1))

	for _, ch := range []<-chan realtime.Event{ch1, ch2} {
		select {
		case got, ok := <-ch:
			require.True(t, ok)
			assert.Equal(t, ev1.ID, got.ID)
			assert.Equal(t, realtime.EventOrderCreated, got.Type)
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for event")
		}
	}

	// Cancelar ctx1 deve remover apenas o assinante 1 e fechar ch1.
	cancel1()
	require.Eventually(t, func() bool {
		return broker.SubscriberCount() == 1
	}, time.Second, 5*time.Millisecond)

	_, ok := <-ch1
	assert.False(t, ok, "ch1 should be closed after context cancellation")

	ev2, err := realtime.NewEvent(realtime.EventOrderUpdated, map[string]any{"status": "confirmado"})
	require.NoError(t, err)
	require.NoError(t, broker.Publish(context.Background(), ev2))

	select {
	case got, ok := <-ch2:
		require.True(t, ok)
		assert.Equal(t, ev2.ID, got.ID)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for second event on ch2")
	}
}

func TestInMemoryBroker_SlowConsumerNonBlocking(t *testing.T) {
	var logBuf bytes.Buffer
	log := logger.NewWithWriter(&logBuf, "development", "warn")
	broker := realtime.NewInMemoryBroker(
		realtime.WithBufferSize(1),
		realtime.WithLogger(log),
	)
	defer func() {
		require.NoError(t, broker.Close())
	}()

	slowCtx, cancelSlow := context.WithCancel(context.Background())
	defer cancelSlow()
	fastCtx, cancelFast := context.WithCancel(context.Background())
	defer cancelFast()

	slowCh, err := broker.Subscribe(slowCtx)
	require.NoError(t, err)
	fastCh, err := broker.Subscribe(fastCtx)
	require.NoError(t, err)

	const total = 10
	fastAck := make(chan struct{})
	fastReceived := make([]realtime.Event, 0, total)
	doneReading := make(chan struct{})
	go func() {
		defer close(doneReading)
		for ev := range fastCh {
			fastReceived = append(fastReceived, ev)
			fastAck <- struct{}{}
		}
	}()

	start := time.Now()
	for i := range total {
		ev, evErr := realtime.NewEvent(realtime.EventOrderCreated, map[string]any{"seq": i})
		require.NoError(t, evErr)
		require.NoError(t, broker.Publish(context.Background(), ev))

		select {
		case <-fastAck:
		case <-time.After(time.Second):
			t.Fatalf("fast subscriber missed event %d", i)
		}
	}
	assert.Less(t, time.Since(start), 500*time.Millisecond, "publish must remain non-blocking")

	cancelFast()
	<-doneReading
	assert.Len(t, fastReceived, total)

	// Slow consumer recebeu apenas 1 evento no buffer; os demais foram descartados.
	assert.Equal(t, int64(total-1), broker.DroppedCount())
	assert.Contains(t, logBuf.String(), "realtime event dropped for slow subscriber")

	firstSlow, ok := <-slowCh
	require.True(t, ok)
	assert.Equal(t, realtime.EventOrderCreated, firstSlow.Type)
}

func TestInMemoryBroker_GracefulShutdownAndValidation(t *testing.T) {
	broker := realtime.NewInMemoryBroker()

	// Assinaturas com contexto ativo antes de Close() não devem causar deadlock.
	ch, err := broker.Subscribe(context.Background())
	require.NoError(t, err)

	// Nil / canceled contexts rejeitados.
	var nilCtx context.Context
	_, err = broker.Subscribe(nilCtx)
	require.ErrorIs(t, err, realtime.ErrInvalidContext)
	err = broker.Publish(nilCtx, realtime.Event{Type: realtime.EventOrderCreated})
	require.ErrorIs(t, err, realtime.ErrInvalidContext)

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = broker.Subscribe(canceledCtx)
	require.ErrorIs(t, err, context.Canceled)
	err = broker.Publish(canceledCtx, realtime.Event{Type: realtime.EventOrderCreated})
	require.ErrorIs(t, err, context.Canceled)

	err = broker.Publish(context.Background(), realtime.Event{Type: realtime.EventType("invalid")})
	require.ErrorIs(t, err, realtime.ErrInvalidEventType)

	// Normalização automática de ID e OccurredAt quando omitidos.
	require.NoError(t, broker.Publish(context.Background(), realtime.Event{
		Type: realtime.EventStockLow,
	}))
	got := <-ch
	assert.NotEmpty(t, got.ID)
	assert.False(t, got.OccurredAt.IsZero())
	assert.Equal(t, json.RawMessage("{}"), got.Data)

	// Encerramento gracioso e idempotente.
	require.NoError(t, broker.Close())
	require.NoError(t, broker.Close())

	_, ok := <-ch
	assert.False(t, ok)
	assert.Equal(t, 0, broker.SubscriberCount())

	_, err = broker.Subscribe(context.Background())
	require.ErrorIs(t, err, realtime.ErrBrokerClosed)
	err = broker.Publish(context.Background(), realtime.Event{Type: realtime.EventOrderCreated})
	require.ErrorIs(t, err, realtime.ErrBrokerClosed)
}

func TestInMemoryBroker_ConcurrentRace(t *testing.T) {
	broker := realtime.NewInMemoryBroker(realtime.WithBufferSize(4))

	const (
		publishers  = 6
		subscribers = 12
		eventsPerGo = 30
	)

	var subWG sync.WaitGroup
	for s := range subscribers {
		subWG.Add(1)
		go func(idx int) {
			defer subWG.Done()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			ch, err := broker.Subscribe(ctx)
			if err != nil {
				assert.True(t, errors.Is(err, realtime.ErrBrokerClosed))
				return
			}

			readCount := 0
			for range ch {
				readCount++
				if idx%3 == 0 && readCount >= 5 {
					cancel()
					return
				}
			}
		}(s)
	}

	var pubWG sync.WaitGroup
	for p := range publishers {
		pubWG.Add(1)
		go func(worker int) {
			defer pubWG.Done()
			for i := range eventsPerGo {
				ev, err := realtime.NewEvent(realtime.EventOrderUpdated, map[string]string{
					"worker": fmt.Sprintf("%d-%d", worker, i),
				})
				require.NoError(t, err)
				err = broker.Publish(context.Background(), ev)
				if err != nil {
					assert.True(t, errors.Is(err, realtime.ErrBrokerClosed))
					return
				}
			}
		}(p)
	}

	pubWG.Wait()
	require.NoError(t, broker.Close())
	subWG.Wait()
	assert.Equal(t, 0, broker.SubscriberCount())
}
