package realtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EventType identifica o tipo de evento emitido em tempo real pelo sistema.
type EventType string

// Tipos de eventos em tempo real suportados no stream de pedidos (SSE).
const (
	EventOrderCreated EventType = "order.created"
	EventOrderUpdated EventType = "order.updated"
	EventOrderExpired EventType = "order.expired"
	EventStockLow     EventType = "stock.low"
)

// ErrInvalidEventType indica que o tipo de evento informado não é reconhecido.
var ErrInvalidEventType = errors.New("invalid realtime event type")

// IsValid informa se o tipo de evento faz parte do contrato SSE suportado.
func (t EventType) IsValid() bool {
	switch t {
	case EventOrderCreated, EventOrderUpdated, EventOrderExpired, EventStockLow:
		return true
	default:
		return false
	}
}

// ParseEventType valida e converte uma string para EventType.
func ParseEventType(raw string) (EventType, error) {
	t := EventType(strings.TrimSpace(raw))
	if !t.IsValid() {
		return "", fmt.Errorf("%w: %q", ErrInvalidEventType, raw)
	}
	return t, nil
}

// Event representa um evento de domínio serializado para publicação no barramento SSE.
type Event struct {
	ID         string          `json:"id"`
	Type       EventType       `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

// NewEvent constrói um Event válido com UUIDv7, timestamp UTC e payload JSON compactado.
func NewEvent(eventType EventType, payload any) (Event, error) {
	if !eventType.IsValid() {
		return Event{}, fmt.Errorf("%w: %q", ErrInvalidEventType, eventType)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Event{}, fmt.Errorf("generate event id: %w", err)
	}

	data, err := marshalEventPayload(payload)
	if err != nil {
		return Event{}, fmt.Errorf("encode event payload: %w", err)
	}

	return Event{
		ID:         id.String(),
		Type:       eventType,
		OccurredAt: time.Now().UTC(),
		Data:       data,
	}, nil
}

func marshalEventPayload(payload any) (json.RawMessage, error) {
	if payload == nil {
		return json.RawMessage("{}"), nil
	}

	var raw []byte
	switch v := payload.(type) {
	case json.RawMessage:
		if len(bytes.TrimSpace(v)) == 0 {
			return json.RawMessage("{}"), nil
		}
		raw = v
	case []byte:
		if len(bytes.TrimSpace(v)) == 0 {
			return json.RawMessage("{}"), nil
		}
		raw = v
	default:
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(encoded), nil
	}

	var compacted bytes.Buffer
	if err := json.Compact(&compacted, raw); err != nil {
		return nil, err
	}
	return json.RawMessage(compacted.Bytes()), nil
}

func normalizeEvent(event Event) (Event, error) {
	if !event.Type.IsValid() {
		return Event{}, fmt.Errorf("%w: %q", ErrInvalidEventType, event.Type)
	}

	if strings.TrimSpace(event.ID) == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return Event{}, fmt.Errorf("generate event id: %w", err)
		}
		event.ID = id.String()
	}

	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	} else {
		event.OccurredAt = event.OccurredAt.UTC()
	}

	data, err := marshalEventPayload(event.Data)
	if err != nil {
		return Event{}, fmt.Errorf("normalize event payload: %w", err)
	}
	event.Data = data

	return event, nil
}
