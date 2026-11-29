package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/response"
)

// Recoverer captura panics nos handlers, registra o stacktrace em log e retorna erro 500 JSON padronizado
// quando nenhum cabeçalho/corpo foi ainda escrito na resposta.
func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww, ok := w.(chimiddleware.WrapResponseWriter)
			if !ok {
				ww = chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			}

			defer func() {
				if rec := recover(); rec != nil {
					if err, isErr := rec.(error); isErr && errors.Is(err, http.ErrAbortHandler) {
						panic(rec)
					}

					if log != nil {
						log.Error("panic recovered",
							slog.String("request_id", GetRequestID(r.Context())),
							slog.Any("panic", rec),
							slog.String("stack", string(debug.Stack())),
						)
					}

					if ww.Status() == 0 && ww.BytesWritten() == 0 {
						response.Error(ww, log, domain.NewInternalError("Erro interno inesperado", nil))
					}
				}
			}()

			next.ServeHTTP(ww, r)
		})
	}
}
