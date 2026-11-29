package realtime

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
)

// DefaultClientBufferSize define o tamanho padrão do buffer por cliente conectado no broker em memória.
const DefaultClientBufferSize = 64

var (
	// ErrBrokerClosed indica tentativa de publicar ou assinar após o encerramento do broker.
	ErrBrokerClosed = errors.New("realtime broker is closed")
	// ErrInvalidContext indica passagem de context.Context nulo em operações do broker.
	ErrInvalidContext = errors.New("context must not be nil")
)

// Publisher publica eventos em tempo real para assinantes conectados.
type Publisher interface {
	Publish(ctx context.Context, event Event) error
}

// Subscriber cria assinaturas canceláveis por contexto para consumo de eventos em tempo real.
type Subscriber interface {
	Subscribe(ctx context.Context) (<-chan Event, error)
}

// Broker define o contrato completo de barramento em tempo real, preparado para
// implementações em memória, Redis Pub/Sub ou PostgreSQL LISTEN/NOTIFY.
type Broker interface {
	Publisher
	Subscriber
	Close() error
}

type brokerOptions struct {
	bufferSize int
	log        *slog.Logger
}

// Option configura o comportamento do InMemoryBroker.
type Option func(*brokerOptions)

// WithBufferSize define a capacidade do canal bufferizado de cada cliente SSE.
func WithBufferSize(size int) Option {
	return func(o *brokerOptions) {
		if size > 0 {
			o.bufferSize = size
		}
	}
}

// WithLogger configura o logger estruturado utilizado para registrar descarte de eventos em consumidores lentos.
func WithLogger(log *slog.Logger) Option {
	return func(o *brokerOptions) {
		o.log = log
	}
}

type subscriberEntry struct {
	ch        chan Event
	closeOnce sync.Once
}

func (s *subscriberEntry) close() {
	s.closeOnce.Do(func() {
		close(s.ch)
	})
}

// InMemoryBroker implementa Broker em memória com fan-out concorrente seguro e envio não bloqueante.
type InMemoryBroker struct {
	mu         sync.Mutex
	subs       map[uint64]*subscriberEntry
	nextID     uint64
	bufferSize int
	closed     bool
	doneCh     chan struct{}
	log        *slog.Logger
	wg         sync.WaitGroup
	dropped    atomic.Int64
}

var (
	_ Publisher  = (*InMemoryBroker)(nil)
	_ Subscriber = (*InMemoryBroker)(nil)
	_ Broker     = (*InMemoryBroker)(nil)
)

// NewInMemoryBroker instancia um barramento SSE em memória thread-safe.
func NewInMemoryBroker(opts ...Option) *InMemoryBroker {
	cfg := brokerOptions{
		bufferSize: DefaultClientBufferSize,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return &InMemoryBroker{
		subs:       make(map[uint64]*subscriberEntry),
		bufferSize: cfg.bufferSize,
		doneCh:     make(chan struct{}),
		log:        cfg.log,
	}
}

// Subscribe registra um novo assinante cujo canal é fechado automaticamente quando ctx é cancelado ou o broker encerra.
func (b *InMemoryBroker) Subscribe(ctx context.Context) (<-chan Event, error) {
	if ctx == nil {
		return nil, ErrInvalidContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil, ErrBrokerClosed
	}
	if err := ctx.Err(); err != nil {
		b.mu.Unlock()
		return nil, err
	}

	b.nextID++
	id := b.nextID
	entry := &subscriberEntry{
		ch: make(chan Event, b.bufferSize),
	}
	b.subs[id] = entry
	b.wg.Add(1)
	b.mu.Unlock()

	go func() {
		defer b.wg.Done()
		select {
		case <-ctx.Done():
			b.removeSubscriber(id)
		case <-b.doneCh:
		}
	}()

	return entry.ch, nil
}

// Publish envia o evento de forma não bloqueante para todos os assinantes ativos.
// Consumidores com buffer cheio têm o evento descartado para proteger publicadores e demais assinantes.
func (b *InMemoryBroker) Publish(ctx context.Context, event Event) error {
	if ctx == nil {
		return ErrInvalidContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	normalized, err := normalizeEvent(event)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return ErrBrokerClosed
	}

	for id, entry := range b.subs {
		select {
		case entry.ch <- normalized:
		default:
			b.dropped.Add(1)
			if b.log != nil {
				b.log.Warn("realtime event dropped for slow subscriber",
					slog.Uint64("subscriber_id", id),
					slog.String("event_type", string(normalized.Type)),
					slog.String("event_id", normalized.ID),
				)
			}
		}
	}

	return nil
}

// Close encerra o broker de forma idempotente, fechando todos os canais de assinantes e aguardando limpeza.
func (b *InMemoryBroker) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	close(b.doneCh)

	entries := make([]*subscriberEntry, 0, len(b.subs))
	for id, entry := range b.subs {
		entries = append(entries, entry)
		delete(b.subs, id)
	}
	b.mu.Unlock()

	for _, entry := range entries {
		entry.close()
	}

	b.wg.Wait()
	return nil
}

// SubscriberCount retorna a quantidade atual de assinantes ativos.
func (b *InMemoryBroker) SubscriberCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs)
}

// DroppedCount retorna o total acumulado de eventos descartados por buffer cheio em consumidores lentos.
func (b *InMemoryBroker) DroppedCount() int64 {
	return b.dropped.Load()
}

func (b *InMemoryBroker) removeSubscriber(id uint64) {
	b.mu.Lock()
	entry, ok := b.subs[id]
	if ok {
		delete(b.subs, id)
	}
	b.mu.Unlock()

	if ok {
		entry.close()
	}
}
