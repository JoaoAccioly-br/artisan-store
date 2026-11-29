package middleware

import (
	"net/http"
	"strings"
)

const (
	// DefaultMaxBodyBytes limita requisições JSON comuns a 1 MiB para evitar abuso de memória.
	DefaultMaxBodyBytes int64 = 1 << 20
	// uploadMultipartOverhead reserva margem para cabeçalhos e boundaries multipart além do arquivo.
	uploadMultipartOverhead int64 = 1 << 20
)

// BodyLimit aplica http.MaxBytesReader sobre o corpo da requisição, usando um limite maior
// apenas na rota de upload de imagem de produto.
func BodyLimit(defaultMaxBytes, uploadMaxBytes int64) func(http.Handler) http.Handler {
	if defaultMaxBytes <= 0 {
		defaultMaxBytes = DefaultMaxBodyBytes
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				limit := defaultMaxBytes
				if isProductImageUploadRoute(r) && uploadMaxBytes > 0 {
					limit = uploadMaxBytes + uploadMultipartOverhead
				}
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isProductImageUploadRoute(r *http.Request) bool {
	return r.Method == http.MethodPost &&
		strings.HasPrefix(r.URL.Path, "/api/v1/admin/products/") &&
		strings.HasSuffix(r.URL.Path, "/image")
}
