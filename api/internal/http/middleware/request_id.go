package middleware

import (
	"context"
	"net/http"
	"regexp"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// RequestIDHeader é o cabeçalho HTTP usado para propagar o identificador da requisição.
const RequestIDHeader = "X-Request-Id"

var validRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID garante um identificador único por requisição, sanitizando valores recebidos
// do cliente e propagando o identificador válido no contexto e no cabeçalho de resposta.
func RequestID(next http.Handler) http.Handler {
	chiReqID := chimiddleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if reqID := chimiddleware.GetReqID(r.Context()); reqID != "" {
			w.Header().Set(RequestIDHeader, reqID)
		}
		next.ServeHTTP(w, r)
	}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if incoming := r.Header.Get(RequestIDHeader); incoming != "" && !validRequestIDPattern.MatchString(incoming) {
			r.Header.Del(RequestIDHeader)
		}
		chiReqID.ServeHTTP(w, r)
	})
}

// GetRequestID retorna o request ID associado ao contexto da requisição.
func GetRequestID(ctx context.Context) string {
	return chimiddleware.GetReqID(ctx)
}
