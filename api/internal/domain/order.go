package domain

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// OrderOrigin identifica o canal pelo qual o pedido foi criado.
type OrderOrigin string

// Origens de pedido suportadas.
const (
	OrderOriginWeb      OrderOrigin = "web"
	OrderOriginCounter  OrderOrigin = "balcao"
	OrderOriginPhone    OrderOrigin = "telefone"
	OrderOriginWhatsApp OrderOrigin = "whatsapp"
)

// IsValid informa se a origem do pedido é suportada.
func (o OrderOrigin) IsValid() bool {
	switch o {
	case OrderOriginWeb, OrderOriginCounter, OrderOriginPhone, OrderOriginWhatsApp:
		return true
	default:
		return false
	}
}

// IsAdminOrigin informa se a origem é permitida para criação administrativa.
func (o OrderOrigin) IsAdminOrigin() bool {
	return o == OrderOriginCounter || o == OrderOriginPhone || o == OrderOriginWhatsApp
}

// ParseOrderOrigin converte e valida uma string para OrderOrigin.
func ParseOrderOrigin(raw string) (OrderOrigin, error) {
	o := OrderOrigin(strings.ToLower(strings.TrimSpace(raw)))
	if !o.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Origem de pedido inválida: %q", raw), map[string]any{
			"origin": "deve ser web, balcao, telefone ou whatsapp",
		})
	}
	return o, nil
}

// OrderType define se o pedido será entregue ou retirado na loja.
type OrderType string

// Tipos de atendimento do pedido.
const (
	OrderTypeDelivery OrderType = "entrega"
	OrderTypePickup   OrderType = "retirada"
)

// AllOrderTypes lista todos os tipos de pedido suportados.
var AllOrderTypes = []OrderType{
	OrderTypeDelivery,
	OrderTypePickup,
}

// IsValid informa se o tipo de pedido é válido.
func (t OrderType) IsValid() bool {
	return t == OrderTypeDelivery || t == OrderTypePickup
}

// ParseOrderType converte e valida uma string para OrderType.
func ParseOrderType(raw string) (OrderType, error) {
	t := OrderType(strings.ToLower(strings.TrimSpace(raw)))
	if !t.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Tipo de pedido inválido: %q", raw), map[string]any{
			"type": "deve ser entrega ou retirada",
		})
	}
	return t, nil
}

// OrderStatus representa o estado atual do pedido na máquina de estados.
type OrderStatus string

// Estados possíveis de um pedido.
const (
	OrderStatusNew            OrderStatus = "novo"
	OrderStatusConfirmed      OrderStatus = "confirmado"
	OrderStatusInPreparation  OrderStatus = "em_preparo"
	OrderStatusReady          OrderStatus = "pronto"
	OrderStatusOutForDelivery OrderStatus = "saiu_para_entrega"
	OrderStatusDelivered      OrderStatus = "entregue"
	OrderStatusPickedUp       OrderStatus = "retirado"
	OrderStatusCancelled      OrderStatus = "cancelado"
)

// AllOrderStatuses lista todos os estados válidos do pedido.
var AllOrderStatuses = []OrderStatus{
	OrderStatusNew,
	OrderStatusConfirmed,
	OrderStatusInPreparation,
	OrderStatusReady,
	OrderStatusOutForDelivery,
	OrderStatusDelivered,
	OrderStatusPickedUp,
	OrderStatusCancelled,
}

// IsValid informa se o status do pedido pertence ao conjunto permitido.
func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusNew,
		OrderStatusConfirmed,
		OrderStatusInPreparation,
		OrderStatusReady,
		OrderStatusOutForDelivery,
		OrderStatusDelivered,
		OrderStatusPickedUp,
		OrderStatusCancelled:
		return true
	default:
		return false
	}
}

// IsTerminal informa se o status representa fim do ciclo de vida do pedido.
func (s OrderStatus) IsTerminal() bool {
	return s == OrderStatusDelivered || s == OrderStatusPickedUp || s == OrderStatusCancelled
}

// ParseOrderStatus converte e valida uma string para OrderStatus.
func ParseOrderStatus(raw string) (OrderStatus, error) {
	s := OrderStatus(strings.ToLower(strings.TrimSpace(raw)))
	if !s.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Status de pedido inválido: %q", raw), map[string]any{
			"status": "status desconhecido",
		})
	}
	return s, nil
}

// PaymentStatus representa a situação do pagamento do pedido.
type PaymentStatus string

// Situações de pagamento suportadas.
const (
	PaymentStatusPending  PaymentStatus = "pendente"
	PaymentStatusPaid     PaymentStatus = "pago"
	PaymentStatusRefunded PaymentStatus = "reembolsado"
	PaymentStatusExpired  PaymentStatus = "expirado"
)

// IsValid informa se o status de pagamento é válido.
func (p PaymentStatus) IsValid() bool {
	switch p {
	case PaymentStatusPending, PaymentStatusPaid, PaymentStatusRefunded, PaymentStatusExpired:
		return true
	default:
		return false
	}
}

// ParsePaymentStatus converte e valida uma string para PaymentStatus.
func ParsePaymentStatus(raw string) (PaymentStatus, error) {
	p := PaymentStatus(strings.ToLower(strings.TrimSpace(raw)))
	if !p.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Status de pagamento inválido: %q", raw), map[string]any{
			"payment_status": "deve ser pendente, pago, reembolsado ou expirado",
		})
	}
	return p, nil
}

// ParsePaymentMethod converte e valida uma string para PaymentMethod.
func ParsePaymentMethod(raw string) (PaymentMethod, error) {
	m := PaymentMethod(strings.ToLower(strings.TrimSpace(raw)))
	if !m.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Forma de pagamento inválida: %q", raw), map[string]any{
			"payment_method": "deve ser pix_online, cartao_entrega, dinheiro_entrega ou pagamento_retirada",
		})
	}
	return m, nil
}

// CancelStockAction define como tratar o estoque ao cancelar um pedido já confirmado.
type CancelStockAction string

// Ações de estoque válidas no cancelamento de pedidos confirmados.
const (
	CancelStockActionRestock CancelStockAction = "restock"
	CancelStockActionLoss    CancelStockAction = "loss"
)

// IsValid informa se a ação de cancelamento é suportada.
func (a CancelStockAction) IsValid() bool {
	return a == CancelStockActionRestock || a == CancelStockActionLoss
}

// ParseCancelStockAction converte e valida uma string para CancelStockAction.
func ParseCancelStockAction(raw string) (CancelStockAction, error) {
	a := CancelStockAction(strings.ToLower(strings.TrimSpace(raw)))
	if !a.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Ação de estoque no cancelamento inválida: %q", raw), map[string]any{
			"stock_action": "deve ser restock ou loss",
		})
	}
	return a, nil
}

// ReservationStatus representa o ciclo de vida de uma reserva vinculada ao pedido.
type ReservationStatus string

// Estados possíveis de uma reserva de estoque de pedido.
const (
	ReservationStatusReserved  ReservationStatus = "reserved"
	ReservationStatusCommitted ReservationStatus = "committed"
	ReservationStatusReleased  ReservationStatus = "released"
	ReservationStatusRestocked ReservationStatus = "restocked"
	ReservationStatusLoss      ReservationStatus = "loss"
)

// Fonte única da verdade para transições válidas da máquina de estados de pedidos.
var orderTransitionsByType = map[OrderType]map[OrderStatus][]OrderStatus{
	OrderTypeDelivery: {
		OrderStatusNew:            {OrderStatusConfirmed, OrderStatusCancelled},
		OrderStatusConfirmed:      {OrderStatusInPreparation, OrderStatusCancelled},
		OrderStatusInPreparation:  {OrderStatusReady, OrderStatusCancelled},
		OrderStatusReady:          {OrderStatusOutForDelivery, OrderStatusCancelled},
		OrderStatusOutForDelivery: {OrderStatusDelivered, OrderStatusCancelled},
		OrderStatusDelivered:      {},
		OrderStatusPickedUp:       {},
		OrderStatusCancelled:      {},
	},
	OrderTypePickup: {
		OrderStatusNew:            {OrderStatusConfirmed, OrderStatusCancelled},
		OrderStatusConfirmed:      {OrderStatusInPreparation, OrderStatusCancelled},
		OrderStatusInPreparation:  {OrderStatusReady, OrderStatusCancelled},
		OrderStatusReady:          {OrderStatusPickedUp, OrderStatusCancelled},
		OrderStatusOutForDelivery: {},
		OrderStatusDelivered:      {},
		OrderStatusPickedUp:       {},
		OrderStatusCancelled:      {},
	},
}

// AllowedNextOrderStatuses retorna uma cópia dos próximos status permitidos a partir de um estado e tipo de pedido.
func AllowedNextOrderStatuses(orderType OrderType, from OrderStatus) []OrderStatus {
	transitions, ok := orderTransitionsByType[orderType]
	if !ok {
		return nil
	}
	next, ok := transitions[from]
	if !ok || len(next) == 0 {
		return []OrderStatus{}
	}
	return slices.Clone(next)
}

// CanTransitionOrderStatus informa se a transição de status é permitida para o tipo de pedido informado.
func CanTransitionOrderStatus(orderType OrderType, from, to OrderStatus) bool {
	transitions, ok := orderTransitionsByType[orderType]
	if !ok {
		return false
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	return slices.Contains(allowed, to)
}

// ValidateOrderTransition valida a transição de status retornando erro tipado caso seja inválida.
func ValidateOrderTransition(orderType OrderType, from, to OrderStatus) error {
	if !orderType.IsValid() {
		return NewValidationError(fmt.Sprintf("Tipo de pedido inválido: %q", orderType), map[string]any{
			"type": "deve ser entrega ou retirada",
		})
	}
	if !from.IsValid() || !to.IsValid() {
		return NewValidationError("Status de pedido inválido para transição", map[string]any{
			"from_status": string(from),
			"to_status":   string(to),
		})
	}
	if !CanTransitionOrderStatus(orderType, from, to) {
		return NewOrderInvalidTransitionError(from, to, orderType)
	}
	return nil
}

// ResolveCancelStockAction valida e resolve a ação de estoque aplicável ao cancelar um pedido no estado atual.
func ResolveCancelStockAction(from OrderStatus, requested *CancelStockAction) (CancelStockAction, error) {
	if from == OrderStatusNew {
		if requested != nil && *requested == CancelStockActionLoss {
			return "", NewValidationError("Ação 'loss' não é permitida para pedidos ainda não confirmados", map[string]any{
				"stock_action": "pedidos em 'novo' apenas liberam a reserva de estoque",
			})
		}
		return "", nil
	}

	if from.IsTerminal() {
		return "", NewOrderInvalidTransitionError(from, OrderStatusCancelled, OrderTypeDelivery)
	}

	action := CancelStockActionRestock
	if requested != nil {
		if !requested.IsValid() {
			return "", NewValidationError("Ação de estoque no cancelamento inválida", map[string]any{
				"stock_action": "deve ser restock ou loss",
			})
		}
		action = *requested
	}

	if action == CancelStockActionLoss && from == OrderStatusConfirmed {
		return "", NewValidationError("Ação 'loss' só é permitida quando o pedido já está em preparo, pronto ou saiu para entrega", map[string]any{
			"stock_action": "use restock para cancelar pedidos ainda em 'confirmado'",
		})
	}

	return action, nil
}

// ValidateOrderPaymentMethod valida compatibilidade entre tipo de pedido, forma de pagamento e troco.
func ValidateOrderPaymentMethod(orderType OrderType, method PaymentMethod, changeForCents *int64, totalCents int64) error {
	details := make(map[string]any)

	if !orderType.IsValid() {
		details["type"] = "deve ser entrega ou retirada"
	}
	if !method.IsValid() {
		details["payment_method"] = "forma de pagamento inválida"
	}
	if len(details) > 0 {
		return NewValidationError("Dados de pagamento inválidos", details)
	}

	switch orderType {
	case OrderTypeDelivery:
		if method == PaymentMethodPickupPayment {
			details["payment_method"] = "pagamento_retirada não é permitido para pedidos de entrega"
		}
	case OrderTypePickup:
		if method == PaymentMethodCardDelivery || method == PaymentMethodCashDelivery {
			details["payment_method"] = "para retirada utilize pix_online ou pagamento_retirada"
		}
	}

	if changeForCents != nil {
		if method != PaymentMethodCashDelivery && method != PaymentMethodPickupPayment {
			details["change_for_cents"] = "troco só pode ser informado para pagamento em dinheiro"
		} else if *changeForCents < totalCents {
			details["change_for_cents"] = "valor para troco deve ser maior ou igual ao total do pedido"
		}
	}

	if len(details) > 0 {
		return NewValidationError("Configuração de pagamento incompatível com o pedido", details)
	}
	return nil
}

// CalculateRecipeUnitCostCents calcula o custo unitário em centavos de uma variante a partir dos insumos da ficha técnica
// usando precisão arbitrária (*big.Int) e arredondamento half-up, evitando erro de ponto flutuante e overflow.
func CalculateRecipeUnitCostCents(items []RecipeItem, yieldUnits int) (int64, error) {
	if yieldUnits <= 0 {
		return 0, NewValidationError("Rendimento da receita deve ser positivo", nil)
	}
	totalMicros := big.NewInt(0)
	for _, it := range items {
		itemMicros := CalculateMaterialQuantityCostMicroCentsBig(it.QuantityMilli, it.AvgCostMicroCents)
		totalMicros.Add(totalMicros, itemMicros)
	}
	return CalculateBatchUnitCostCentsBig(totalMicros, yieldUnits)
}

// GeneratePublicToken gera um token aleatório criptograficamente seguro para acompanhamento público do pedido.
func GeneratePublicToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate public token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// VerifyPublicToken compara o token público em tempo constante para evitar ataques de timing.
func VerifyPublicToken(expected, provided string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

// DeliveryAddress armazena o snapshot do endereço de entrega no pedido.
type DeliveryAddress struct {
	Street       string `json:"street"`
	Number       string `json:"number"`
	Complement   string `json:"complement,omitempty"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
	ZipCode      string `json:"zip_code"`
	Reference    string `json:"reference,omitempty"`
}

// OrderItem representa um item congelado (preço e custo unitário snapshot) dentro de um pedido.
type OrderItem struct {
	ID                    uuid.UUID
	OrderID               uuid.UUID
	ProductID             uuid.UUID
	ProductVariantID      uuid.UUID
	ProductNameSnapshot   string
	VariantNameSnapshot   string
	ServiceTypeSnapshot   ServiceType
	PriceSnapshotCents    int64
	UnitCostSnapshotCents int64
	Quantity              int
	Notes                 string
	CreatedAt             time.Time
}

// LineTotalCents retorna o valor total da linha (preço unitário congelado * quantidade).
func (i OrderItem) LineTotalCents() int64 {
	return i.PriceSnapshotCents * int64(i.Quantity)
}

// Order representa um pedido da doceria com snapshots comerciais, financeiros e de reserva.
type Order struct {
	ID                   uuid.UUID
	OrderNumber          int64
	PublicToken          string
	CustomerID           *uuid.UUID
	CustomerName         string
	CustomerPhone        string
	CustomerEmail        string
	DeliveryAddress      *DeliveryAddress
	Origin               OrderOrigin
	Type                 OrderType
	Status               OrderStatus
	SubtotalCents        int64
	DeliveryFeeCents     int64
	DiscountCents        int64
	TotalCents           int64
	ChangeForCents       *int64
	PaymentMethod        PaymentMethod
	PaymentStatus        PaymentStatus
	Notes                string
	CancellationReason   string
	ScheduledFor         *time.Time
	ReservationExpiresAt *time.Time
	CreatedBy            *uuid.UUID
	ConfirmedAt          *time.Time
	CancelledAt          *time.Time
	Items                []OrderItem
	LowStockAlerts       []StockAlert
	Payment              *PaymentSummary
	Delivery             *DeliverySummary
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// OrderStockReservation registra a quantidade reservada/baixada por alvo de estoque para um pedido.
type OrderStockReservation struct {
	ID         uuid.UUID
	OrderID    uuid.UUID
	TargetType StockTargetType
	TargetID   uuid.UUID
	Quantity   int64
	Status     ReservationStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
