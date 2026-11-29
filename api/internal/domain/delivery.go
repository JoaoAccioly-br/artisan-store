package domain

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DeliveryStatus representa o estado atual de uma entrega.
type DeliveryStatus string

// Estados possíveis de uma entrega.
const (
	DeliveryStatusPending   DeliveryStatus = "pendente"
	DeliveryStatusAssigned  DeliveryStatus = "atribuida"
	DeliveryStatusOut       DeliveryStatus = "em_rota"
	DeliveryStatusDelivered DeliveryStatus = "entregue"
	DeliveryStatusFailed    DeliveryStatus = "falhou"
)

// AllDeliveryStatuses lista todos os estados válidos de entrega.
var AllDeliveryStatuses = []DeliveryStatus{
	DeliveryStatusPending,
	DeliveryStatusAssigned,
	DeliveryStatusOut,
	DeliveryStatusDelivered,
	DeliveryStatusFailed,
}

// IsValid informa se o status de entrega é válido.
func (s DeliveryStatus) IsValid() bool {
	switch s {
	case DeliveryStatusPending,
		DeliveryStatusAssigned,
		DeliveryStatusOut,
		DeliveryStatusDelivered,
		DeliveryStatusFailed:
		return true
	default:
		return false
	}
}

// IsTerminal informa se a entrega foi concluída com sucesso.
func (s DeliveryStatus) IsTerminal() bool {
	return s == DeliveryStatusDelivered
}

// ParseDeliveryStatus converte e valida uma string para DeliveryStatus.
func ParseDeliveryStatus(raw string) (DeliveryStatus, error) {
	s := DeliveryStatus(strings.ToLower(strings.TrimSpace(raw)))
	if !s.IsValid() {
		return "", NewValidationError(fmt.Sprintf("Status de entrega inválido: %q", raw), map[string]any{
			"status": "deve ser pendente, atribuida, em_rota, entregue ou falhou",
		})
	}
	return s, nil
}

// Fonte única da verdade para transições válidas da máquina de estados de entregas.
var deliveryTransitions = map[DeliveryStatus][]DeliveryStatus{
	DeliveryStatusPending:   {DeliveryStatusAssigned, DeliveryStatusFailed},
	DeliveryStatusAssigned:  {DeliveryStatusOut, DeliveryStatusFailed},
	DeliveryStatusOut:       {DeliveryStatusDelivered, DeliveryStatusFailed},
	DeliveryStatusDelivered: {},
	DeliveryStatusFailed:    {DeliveryStatusAssigned},
}

// CanTransitionDeliveryStatus informa se uma transição de entrega é permitida.
func CanTransitionDeliveryStatus(from, to DeliveryStatus) bool {
	allowed, ok := deliveryTransitions[from]
	if !ok {
		return false
	}
	return slices.Contains(allowed, to)
}

// ValidateDeliveryTransition valida a transição de status da entrega retornando erro tipado caso inválida.
func ValidateDeliveryTransition(from, to DeliveryStatus) error {
	if !from.IsValid() || !to.IsValid() {
		return NewValidationError("Status de entrega inválido para transição", map[string]any{
			"from_status": string(from),
			"to_status":   string(to),
		})
	}
	if !CanTransitionDeliveryStatus(from, to) {
		return NewDeliveryInvalidTransitionError(from, to)
	}
	return nil
}

// DeliveryZone representa uma zona de entrega configurada por bairro e/ou faixa de CEP.
type DeliveryZone struct {
	ID               uuid.UUID
	Neighborhood     string
	CEPStart         string
	CEPEnd           string
	FeeCents         int64
	EstimatedMinutes int
	Active           bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// DeliveryQuote representa o resultado de uma cotação de frete.
type DeliveryQuote struct {
	ZoneID           uuid.UUID
	Neighborhood     string
	FeeCents         int64
	EstimatedMinutes int
}

// DeliverySummary resume os dados principais da entrega embutidos no pedido.
type DeliverySummary struct {
	ID               uuid.UUID
	Status           DeliveryStatus
	DriverID         *uuid.UUID
	FeeCents         int64
	EstimatedMinutes *int
	DispatchedAt     *time.Time
	DeliveredAt      *time.Time
}

// Delivery representa o acompanhamento logístico completo de uma entrega.
type Delivery struct {
	ID               uuid.UUID
	OrderID          uuid.UUID
	OrderNumber      int64
	CustomerName     string
	CustomerPhone    string
	PaymentMethod    PaymentMethod
	PaymentStatus    PaymentStatus
	TotalCents       int64
	ChangeForCents   *int64
	DriverID         *uuid.UUID
	DriverName       string
	DeliveryZoneID   *uuid.UUID
	AddressSnapshot  DeliveryAddress
	Status           DeliveryStatus
	FeeCents         int64
	EstimatedMinutes *int
	FailureReason    string
	DispatchedAt     *time.Time
	DeliveredAt      *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Summary retorna o resumo compacto da entrega para composição em respostas de pedido.
func (d Delivery) Summary() *DeliverySummary {
	return &DeliverySummary{
		ID:               d.ID,
		Status:           d.Status,
		DriverID:         d.DriverID,
		FeeCents:         d.FeeCents,
		EstimatedMinutes: d.EstimatedMinutes,
		DispatchedAt:     d.DispatchedAt,
		DeliveredAt:      d.DeliveredAt,
	}
}

// MatchDeliveryZone resolve a melhor zona de entrega ativa para um CEP (prioritário, menor faixa vence)
// com fallback por nome de bairro (case-insensitive).
func MatchDeliveryZone(zones []DeliveryZone, zipDigits, neighborhood string) (*DeliveryZone, bool) {
	if zipDigits != "" {
		var best *DeliveryZone
		var bestSpan int64
		for i := range zones {
			z := &zones[i]
			if !z.Active || z.CEPStart == "" || z.CEPEnd == "" {
				continue
			}
			if zipDigits < z.CEPStart || zipDigits > z.CEPEnd {
				continue
			}
			span := cepRangeSpan(z.CEPStart, z.CEPEnd)
			if best == nil || span < bestSpan ||
				(span == bestSpan && z.FeeCents < best.FeeCents) ||
				(span == bestSpan && z.FeeCents == best.FeeCents && bytes.Compare(z.ID[:], best.ID[:]) < 0) {
				best = z
				bestSpan = span
			}
		}
		if best != nil {
			copied := *best
			return &copied, true
		}
	}

	targetNeighborhood := strings.TrimSpace(neighborhood)
	if targetNeighborhood != "" {
		var best *DeliveryZone
		for i := range zones {
			z := &zones[i]
			if !z.Active {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(z.Neighborhood), targetNeighborhood) {
				continue
			}
			// Prefere zonas puramente por bairro (sem faixa de CEP restrita) ou menor taxa como desempate.
			if best == nil ||
				(z.CEPStart == "" && best.CEPStart != "") ||
				(z.CEPStart == best.CEPStart && z.FeeCents < best.FeeCents) ||
				(z.CEPStart == best.CEPStart && z.FeeCents == best.FeeCents && bytes.Compare(z.ID[:], best.ID[:]) < 0) {
				best = z
			}
		}
		if best != nil {
			copied := *best
			return &copied, true
		}
	}

	return nil, false
}

func cepRangeSpan(start, end string) int64 {
	s, err1 := strconv.ParseInt(start, 10, 64)
	e, err2 := strconv.ParseInt(end, 10, 64)
	if err1 != nil || err2 != nil || e < s {
		return 1<<62 - 1
	}
	return e - s
}
