package realtime

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"
)

// DefaultHeartbeatComment define o texto padrão emitido nos comentários de keepalive SSE.
const DefaultHeartbeatComment = "keepalive"

// DefaultRetryInterval define o intervalo padrão de reconexão informado via diretiva retry SSE.
const DefaultRetryInterval = 3 * time.Second

// FormatEvent serializa um Event no formato Server-Sent Events (id, event, data e linha em branco).
func FormatEvent(event Event) ([]byte, error) {
	if !event.Type.IsValid() {
		return nil, fmt.Errorf("%w: %q", ErrInvalidEventType, event.Type)
	}

	data, err := marshalEventPayload(event.Data)
	if err != nil {
		return nil, fmt.Errorf("format event payload: %w", err)
	}

	var buf bytes.Buffer
	if id := sanitizeSSEField(event.ID); id != "" {
		buf.WriteString("id: ")
		buf.WriteString(id)
		buf.WriteByte('\n')
	}

	buf.WriteString("event: ")
	buf.WriteString(sanitizeSSEField(string(event.Type)))
	buf.WriteByte('\n')

	lines := bytes.Split(data, []byte("\n"))
	for _, line := range lines {
		line = bytes.TrimSuffix(line, []byte("\r"))
		buf.WriteString("data: ")
		buf.Write(line)
		buf.WriteByte('\n')
	}

	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// WriteEvent escreve um evento formatado no padrão SSE diretamente em w.
func WriteEvent(w io.Writer, event Event) error {
	formatted, err := FormatEvent(event)
	if err != nil {
		return err
	}
	_, err = w.Write(formatted)
	return err
}

// FormatRetry gera a diretiva SSE `retry: <ms>` para instruir reconexão automática do cliente.
func FormatRetry(d time.Duration) []byte {
	ms := d.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	return fmt.Appendf(nil, "retry: %d\n\n", ms)
}

// WriteRetry escreve a diretiva SSE `retry` em w.
func WriteRetry(w io.Writer, d time.Duration) error {
	_, err := w.Write(FormatRetry(d))
	return err
}

// FormatHeartbeat gera um comentário SSE (`: <texto>`) usado como heartbeat/keepalive.
func FormatHeartbeat(comment string) []byte {
	sanitized := sanitizeSSEField(comment)
	if sanitized == "" {
		sanitized = DefaultHeartbeatComment
	}
	return fmt.Appendf(nil, ": %s\n\n", sanitized)
}

// WriteHeartbeat escreve um comentário de heartbeat SSE em w.
func WriteHeartbeat(w io.Writer, comment string) error {
	_, err := w.Write(FormatHeartbeat(comment))
	return err
}

func sanitizeSSEField(value string) string {
	cleaned := strings.ReplaceAll(value, "\r", "")
	cleaned = strings.ReplaceAll(cleaned, "\n", "")
	return strings.TrimSpace(cleaned)
}
