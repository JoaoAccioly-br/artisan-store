package domain

import (
	"errors"
	"fmt"
)

// ErrorCode representa os códigos de erro de domínio expostos pela API.
type ErrorCode string

// Códigos de erro de domínio padronizados da API.
const (
	CodeValidation         ErrorCode = "VALIDATION_ERROR"
	CodeInvalidJSON        ErrorCode = "INVALID_JSON"
	CodePayloadTooLarge    ErrorCode = "PAYLOAD_TOO_LARGE"
	CodeNotFound           ErrorCode = "RESOURCE_NOT_FOUND"
	CodeConflict           ErrorCode = "RESOURCE_CONFLICT"
	CodeUnauthorized       ErrorCode = "UNAUTHORIZED"
	CodeForbidden          ErrorCode = "FORBIDDEN"
	CodeRateLimited        ErrorCode = "RATE_LIMITED"
	CodeMethodNotAllowed   ErrorCode = "METHOD_NOT_ALLOWED"
	CodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
	CodeInternal           ErrorCode = "INTERNAL_ERROR"
)

// Error encapsula um erro de domínio tipado com código, mensagem e detalhes opcionais.
type Error struct {
	Code    ErrorCode
	Message string
	Details map[string]any
	Err     error
}

// Error implementa a interface padrão error.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap permite compatibilidade com errors.Is e errors.As.
func (e *Error) Unwrap() error {
	return e.Err
}

// NewValidationError cria um erro de validação com mapa opcional de campos.
func NewValidationError(message string, details map[string]any) *Error {
	return &Error{
		Code:    CodeValidation,
		Message: message,
		Details: details,
	}
}

// NewInvalidJSONError cria um erro para corpo JSON malformado.
func NewInvalidJSONError(err error) *Error {
	return &Error{
		Code:    CodeInvalidJSON,
		Message: "Corpo da requisição em JSON inválido",
		Err:     err,
	}
}

// NewPayloadTooLargeError cria um erro para requisições cujo corpo excede o limite permitido.
func NewPayloadTooLargeError(message string) *Error {
	return &Error{
		Code:    CodePayloadTooLarge,
		Message: message,
	}
}

// NewNotFoundError cria um erro para recurso inexistente.
func NewNotFoundError(message string) *Error {
	return &Error{
		Code:    CodeNotFound,
		Message: message,
	}
}

// NewConflictError cria um erro para conflito de estado ou unicidade.
func NewConflictError(message string) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: message,
	}
}

// NewConflictWithDetailsError cria um erro de conflito com metadados estruturados.
func NewConflictWithDetailsError(message string, details map[string]any) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: message,
		Details: details,
	}
}

// NewOrderInvalidTransitionError cria um erro tipado para transição inválida na máquina de estados de pedido.
func NewOrderInvalidTransitionError(from, to OrderStatus, orderType OrderType) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: fmt.Sprintf("Transição de status inválida de %q para %q (tipo %q)", from, to, orderType),
		Details: map[string]any{
			"reason":      "ORDER_INVALID_TRANSITION",
			"from_status": string(from),
			"to_status":   string(to),
			"order_type":  string(orderType),
		},
	}
}

// NewStoreClosedError cria um erro tipado indicando que a loja está fechada para pedidos imediatos.
func NewStoreClosedError(message string, allowScheduling bool) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: message,
		Details: map[string]any{
			"reason":           "STORE_CLOSED",
			"allow_scheduling": allowScheduling,
		},
	}
}

// NewInsufficientStockError cria um erro tipado detalhando faltas de estoque de variações ou materiais.
func NewInsufficientStockError(message string, shortages []map[string]any) *Error {
	details := map[string]any{
		"reason": "INSUFFICIENT_STOCK",
	}
	if len(shortages) > 0 {
		details["shortages"] = shortages
	}
	return &Error{
		Code:    CodeConflict,
		Message: message,
		Details: details,
	}
}

// NewIdempotencyConflictError cria um erro tipado para reutilização de Idempotency-Key com payload divergente.
func NewIdempotencyConflictError(message string) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: message,
		Details: map[string]any{
			"reason": "IDEMPOTENCY_KEY_CONFLICT",
		},
	}
}

// NewDeliveryZoneNotCoveredError cria um erro tipado indicando endereço fora da área de entrega coberta.
func NewDeliveryZoneNotCoveredError(message string, details map[string]any) *Error {
	merged := map[string]any{
		"reason": "DELIVERY_ZONE_NOT_COVERED",
	}
	for k, v := range details {
		merged[k] = v
	}
	return &Error{
		Code:    CodeConflict,
		Message: message,
		Details: merged,
	}
}

// NewDeliveryInvalidTransitionError cria um erro tipado para transição inválida na máquina de estados de entrega.
func NewDeliveryInvalidTransitionError(from, to DeliveryStatus) *Error {
	return &Error{
		Code:    CodeConflict,
		Message: fmt.Sprintf("Transição de entrega inválida de %q para %q", from, to),
		Details: map[string]any{
			"reason":      "DELIVERY_INVALID_TRANSITION",
			"from_status": string(from),
			"to_status":   string(to),
		},
	}
}

// NewInvalidWebhookSignatureError cria um erro tipado para falha na verificação HMAC de webhook.
func NewInvalidWebhookSignatureError(message string) *Error {
	return &Error{
		Code:    CodeUnauthorized,
		Message: message,
		Details: map[string]any{
			"reason": "INVALID_WEBHOOK_SIGNATURE",
		},
	}
}

// NewUnauthorizedError cria um erro de autenticação ausente ou inválida.
func NewUnauthorizedError(message string) *Error {
	return &Error{
		Code:    CodeUnauthorized,
		Message: message,
	}
}

// NewForbiddenError cria um erro de permissão insuficiente.
func NewForbiddenError(message string) *Error {
	return &Error{
		Code:    CodeForbidden,
		Message: message,
	}
}

// NewRateLimitedError cria um erro de limite de requisições excedido.
func NewRateLimitedError(message string) *Error {
	return &Error{
		Code:    CodeRateLimited,
		Message: message,
	}
}

// NewServiceUnavailableError cria um erro de dependência externa indisponível.
func NewServiceUnavailableError(message string, err error) *Error {
	return &Error{
		Code:    CodeServiceUnavailable,
		Message: message,
		Err:     err,
	}
}

// NewInternalError cria um erro interno encapsulando a causa original para log.
func NewInternalError(message string, err error) *Error {
	return &Error{
		Code:    CodeInternal,
		Message: message,
		Err:     err,
	}
}

// AsDomainError extrai um *domain.Error da cadeia de erros, se existir.
func AsDomainError(err error) (*Error, bool) {
	var domErr *Error
	if errors.As(err, &domErr) {
		return domErr, true
	}
	return nil, false
}
