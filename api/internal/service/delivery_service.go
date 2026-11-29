package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

// CreateDeliveryZoneInput agrupa os dados para criar uma zona de entrega.
type CreateDeliveryZoneInput struct {
	Neighborhood     string
	CEPStart         string
	CEPEnd           string
	FeeCents         int64
	EstimatedMinutes int
	Active           bool
}

// UpdateDeliveryZoneInput agrupa os campos editáveis de uma zona de entrega.
type UpdateDeliveryZoneInput struct {
	Neighborhood     *string
	CEPStart         *string
	CEPEnd           *string
	FeeCents         *int64
	EstimatedMinutes *int
	Active           *bool
}

// DeliveryListFilter define filtros de listagem de entregas.
type DeliveryListFilter struct {
	Status   *domain.DeliveryStatus
	DriverID *uuid.UUID
}

// UpdateDeliveryStatusInput define a transição de status solicitada para uma entrega.
type UpdateDeliveryStatusInput struct {
	Status        domain.DeliveryStatus
	FailureReason string
}

// DeliveryService gerencia zonas de entrega, cotações públicas e ciclo de vida de entregas com sincronização de pedidos.
type DeliveryService struct {
	queries   sqlc.Querier
	runInTx   orderTxRunner
	publisher OrderEventPublisher
	log       *slog.Logger
	nowFunc   func() time.Time
}

// NewDeliveryService constrói uma instância de DeliveryService validando suas dependências.
func NewDeliveryService(pool *pgxpool.Pool, publisher OrderEventPublisher, log *slog.Logger) (*DeliveryService, error) {
	if pool == nil {
		return nil, errors.New("delivery service requires database pool")
	}
	return newDeliveryServiceWithQuerier(
		sqlc.New(pool),
		func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return repository.WithTx(ctx, pool, func(q *sqlc.Queries) error {
				return fn(q)
			})
		},
		publisher,
		log,
	), nil
}

func newDeliveryServiceWithQuerier(
	queries sqlc.Querier,
	runInTx orderTxRunner,
	publisher OrderEventPublisher,
	log *slog.Logger,
) *DeliveryService {
	if publisher == nil {
		publisher = noopOrderEventPublisher{}
	}
	if log == nil {
		log = slog.Default()
	}
	return &DeliveryService{
		queries:   queries,
		runInTx:   runInTx,
		publisher: publisher,
		log:       log,
		nowFunc:   time.Now,
	}
}

// QuoteDelivery calcula taxa e tempo estimado para um CEP e/ou bairro consultando zonas ativas.
func (s *DeliveryService) QuoteDelivery(ctx context.Context, zipCode, neighborhood string) (*domain.DeliveryQuote, error) {
	trimmedZip := strings.TrimSpace(zipCode)
	trimmedNeighborhood := strings.TrimSpace(neighborhood)
	if trimmedZip == "" && trimmedNeighborhood == "" {
		return nil, domain.NewValidationError("Informe zip_code ou neighborhood para cotar a entrega", map[string]any{
			"zip_code": "informe o CEP ou o bairro",
		})
	}

	var zipDigits string
	if trimmedZip != "" {
		normalized, err := domain.NormalizeCEP(trimmedZip)
		if err != nil {
			return nil, err
		}
		zipDigits = normalized
	}

	rows, err := s.queries.ListActiveDeliveryZones(ctx)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao consultar zonas de entrega", err)
	}

	zones := mapSQLCDeliveryZones(rows)
	matched, ok := domain.MatchDeliveryZone(zones, zipDigits, trimmedNeighborhood)
	if !ok {
		return nil, domain.NewDeliveryZoneNotCoveredError("Endereço fora da área de entrega atendida", map[string]any{
			"zip_code":     trimmedZip,
			"neighborhood": trimmedNeighborhood,
		})
	}

	return &domain.DeliveryQuote{
		ZoneID:           matched.ID,
		Neighborhood:     matched.Neighborhood,
		FeeCents:         matched.FeeCents,
		EstimatedMinutes: matched.EstimatedMinutes,
	}, nil
}

// ListDeliveryZones lista zonas de entrega paginadas com filtro opcional de status ativo.
func (s *DeliveryService) ListDeliveryZones(ctx context.Context, active *bool, page, pageSize int) ([]domain.DeliveryZone, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var activeParam pgtype.Bool
	if active != nil {
		activeParam = pgtype.Bool{Bool: *active, Valid: true}
	}

	total, err := s.queries.CountDeliveryZones(ctx, activeParam)
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar zonas de entrega", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListDeliveryZones(ctx, sqlc.ListDeliveryZonesParams{
		Active: activeParam,
		Limit:  int32(pageSize),
		Offset: offset,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar zonas de entrega", err)
	}

	return mapSQLCDeliveryZones(rows), domain.NewPaginationMeta(page, pageSize, total), nil
}

// GetDeliveryZone busca uma zona de entrega pelo identificador.
func (s *DeliveryService) GetDeliveryZone(ctx context.Context, zoneID uuid.UUID) (*domain.DeliveryZone, error) {
	row, err := s.queries.GetDeliveryZoneByID(ctx, zoneID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Zona de entrega não encontrada")
		}
		return nil, domain.NewInternalError("Erro ao buscar zona de entrega", err)
	}
	z := mapSQLCDeliveryZone(row)
	return &z, nil
}

// CreateDeliveryZone cadastra uma nova zona de entrega validando bairro, faixa de CEP, taxa e prazo.
func (s *DeliveryService) CreateDeliveryZone(ctx context.Context, input CreateDeliveryZoneInput) (*domain.DeliveryZone, error) {
	neighborhood := strings.TrimSpace(input.Neighborhood)
	cepStart, cepEnd, err := validateDeliveryZoneFields(neighborhood, input.CEPStart, input.CEPEnd, input.FeeCents, input.EstimatedMinutes)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar identificador da zona de entrega", err)
	}

	row, err := s.queries.CreateDeliveryZone(ctx, sqlc.CreateDeliveryZoneParams{
		ID:               id,
		Neighborhood:     neighborhood,
		CepStart:         cepStart,
		CepEnd:           cepEnd,
		FeeCents:         input.FeeCents,
		EstimatedMinutes: int32(input.EstimatedMinutes),
		Active:           input.Active,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao criar zona de entrega", err)
	}

	z := mapSQLCDeliveryZone(row)
	return &z, nil
}

// UpdateDeliveryZone atualiza uma zona de entrega existente.
func (s *DeliveryService) UpdateDeliveryZone(ctx context.Context, zoneID uuid.UUID, input UpdateDeliveryZoneInput) (*domain.DeliveryZone, error) {
	cur, err := s.queries.GetDeliveryZoneByID(ctx, zoneID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Zona de entrega não encontrada")
		}
		return nil, domain.NewInternalError("Erro ao buscar zona de entrega", err)
	}

	neighborhood := cur.Neighborhood
	if input.Neighborhood != nil {
		neighborhood = strings.TrimSpace(*input.Neighborhood)
	}
	rawStart := cur.CepStart
	if input.CEPStart != nil {
		rawStart = *input.CEPStart
	}
	rawEnd := cur.CepEnd
	if input.CEPEnd != nil {
		rawEnd = *input.CEPEnd
	}
	feeCents := cur.FeeCents
	if input.FeeCents != nil {
		feeCents = *input.FeeCents
	}
	estMinutes := int(cur.EstimatedMinutes)
	if input.EstimatedMinutes != nil {
		estMinutes = *input.EstimatedMinutes
	}
	active := cur.Active
	if input.Active != nil {
		active = *input.Active
	}

	cepStart, cepEnd, valErr := validateDeliveryZoneFields(neighborhood, rawStart, rawEnd, feeCents, estMinutes)
	if valErr != nil {
		return nil, valErr
	}

	saved, err := s.queries.UpdateDeliveryZone(ctx, sqlc.UpdateDeliveryZoneParams{
		ID:               zoneID,
		Neighborhood:     neighborhood,
		CepStart:         cepStart,
		CepEnd:           cepEnd,
		FeeCents:         feeCents,
		EstimatedMinutes: int32(estMinutes),
		Active:           active,
	})
	if err != nil {
		return nil, domain.NewInternalError("Erro ao atualizar zona de entrega", err)
	}

	z := mapSQLCDeliveryZone(saved)
	return &z, nil
}

// DeleteDeliveryZone remove uma zona sem entregas vinculadas.
func (s *DeliveryService) DeleteDeliveryZone(ctx context.Context, zoneID uuid.UUID) error {
	count, err := s.queries.CountDeliveriesByZoneID(ctx, pgtype.UUID{Bytes: zoneID, Valid: true})
	if err != nil {
		return domain.NewInternalError("Erro ao verificar entregas vinculadas à zona", err)
	}
	if count > 0 {
		return domain.NewConflictError("Zona de entrega possui entregas vinculadas; desative-a em vez de excluir")
	}

	deleted, err := s.queries.DeleteDeliveryZone(ctx, zoneID)
	if err != nil {
		return domain.NewInternalError("Erro ao remover zona de entrega", err)
	}
	if deleted == 0 {
		return domain.NewNotFoundError("Zona de entrega não encontrada")
	}
	return nil
}

// ListDeliveries lista entregas paginadas aplicando isolamento RBAC para entregadores.
func (s *DeliveryService) ListDeliveries(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole domain.Role,
	filter DeliveryListFilter,
	page, pageSize int,
) ([]domain.Delivery, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var statusParam pgtype.Text
	if filter.Status != nil {
		if !filter.Status.IsValid() {
			return nil, domain.PaginationMeta{}, domain.NewValidationError("Status de entrega inválido", map[string]any{
				"status": "deve ser pendente, atribuida, em_rota, entregue ou falhou",
			})
		}
		statusParam = pgtype.Text{String: string(*filter.Status), Valid: true}
	}

	var viewerDriverParam pgtype.UUID
	if actorRole == domain.RoleEntregador {
		if filter.DriverID != nil && *filter.DriverID != actorID {
			return nil, domain.PaginationMeta{}, domain.NewForbiddenError("Entregador só pode consultar suas próprias entregas")
		}
		viewerDriverParam = pgtype.UUID{Bytes: actorID, Valid: true}
	}

	driverParam := toPGTypeUUID(filter.DriverID)

	total, err := s.queries.CountDeliveries(ctx, sqlc.CountDeliveriesParams{
		Status:         statusParam,
		DriverID:       driverParam,
		ViewerDriverID: viewerDriverParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar entregas", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListDeliveries(ctx, sqlc.ListDeliveriesParams{
		Status:         statusParam,
		DriverID:       driverParam,
		ViewerDriverID: viewerDriverParam,
		Limit:          int32(pageSize),
		Offset:         offset,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar entregas", err)
	}

	out := make([]domain.Delivery, 0, len(rows))
	for _, r := range rows {
		mapped, mapErr := mapSQLCListDeliveryRow(r)
		if mapErr != nil {
			return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao decodificar entrega", mapErr)
		}
		out = append(out, mapped)
	}
	return out, domain.NewPaginationMeta(page, pageSize, total), nil
}

// GetDelivery busca os detalhes de uma entrega aplicando isolamento RBAC para entregadores.
func (s *DeliveryService) GetDelivery(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole domain.Role,
	deliveryID uuid.UUID,
) (*domain.Delivery, error) {
	row, err := s.queries.GetDeliveryByID(ctx, deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Entrega não encontrada")
		}
		return nil, domain.NewInternalError("Erro ao buscar entrega", err)
	}

	d, mapErr := mapSQLCGetDeliveryRow(row)
	if mapErr != nil {
		return nil, domain.NewInternalError("Erro ao decodificar entrega", mapErr)
	}

	if actorRole == domain.RoleEntregador && d.DriverID != nil && *d.DriverID != actorID {
		return nil, domain.NewForbiddenError("Entregador não pode visualizar entrega atribuída a outro entregador")
	}

	return &d, nil
}

// AssignDeliveryDriver atribui ou reatribui um entregador ativo à entrega (suporta reenvio após falha).
func (s *DeliveryService) AssignDeliveryDriver(ctx context.Context, deliveryID, driverID uuid.UUID) (*domain.Delivery, error) {
	if driverID == uuid.Nil {
		return nil, domain.NewValidationError("Entregador inválido", map[string]any{
			"driver_id": "driver_id é obrigatório",
		})
	}

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		delRow, err := q.GetDeliveryByIDForUpdate(ctx, deliveryID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Entrega não encontrada")
			}
			return domain.NewInternalError("Erro ao bloquear entrega para atribuição", err)
		}

		curStatus := domain.DeliveryStatus(delRow.Status)
		// Permite atribuir em pendente, falhou (reagendamento) ou reatribuir enquanto ainda em atribuida.
		if curStatus != domain.DeliveryStatusAssigned {
			if valErr := domain.ValidateDeliveryTransition(curStatus, domain.DeliveryStatusAssigned); valErr != nil {
				return valErr
			}
		}

		driverRow, err := q.GetUserByID(ctx, driverID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Entregador não encontrado")
			}
			return domain.NewInternalError("Erro ao consultar usuário entregador", err)
		}
		if !driverRow.Active {
			return domain.NewValidationError("Usuário entregador está inativo", map[string]any{
				"driver_id": "selecione um usuário ativo",
			})
		}
		driverRole := domain.Role(driverRow.Role)
		if driverRole != domain.RoleEntregador && driverRole != domain.RoleAdmin {
			return domain.NewValidationError("Usuário selecionado não possui papel de entregador ou admin", map[string]any{
				"driver_id": "papel deve ser entregador ou admin",
			})
		}

		if _, err := q.AssignDeliveryDriver(ctx, sqlc.AssignDeliveryDriverParams{
			ID:       deliveryID,
			DriverID: pgtype.UUID{Bytes: driverID, Valid: true},
			Status:   string(domain.DeliveryStatusAssigned),
		}); err != nil {
			return domain.NewInternalError("Erro ao atribuir entregador", err)
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	row, err := s.queries.GetDeliveryByID(ctx, deliveryID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar entrega atualizada", err)
	}
	d, mapErr := mapSQLCGetDeliveryRow(row)
	if mapErr != nil {
		return nil, domain.NewInternalError("Erro ao decodificar entrega atualizada", mapErr)
	}
	return &d, nil
}

// UpdateDeliveryStatus avança o status da entrega conforme a máquina de estados e sincroniza o pedido vinculado.
func (s *DeliveryService) UpdateDeliveryStatus(
	ctx context.Context,
	actorID uuid.UUID,
	actorRole domain.Role,
	deliveryID uuid.UUID,
	input UpdateDeliveryStatusInput,
) (*domain.Delivery, error) {
	if !input.Status.IsValid() {
		return nil, domain.NewValidationError("Status de entrega inválido", map[string]any{
			"status": "deve ser pendente, atribuida, em_rota, entregue ou falhou",
		})
	}

	failureReason := strings.TrimSpace(input.FailureReason)
	if input.Status == domain.DeliveryStatusFailed && failureReason == "" {
		return nil, domain.NewValidationError("Motivo da falha é obrigatório quando status = falhou", map[string]any{
			"failure_reason": "informe o motivo da falha na entrega",
		})
	}

	now := s.nowFunc().UTC()
	var syncedEvent *OrderUpdatedEvent

	// Leitura prévia sem lock para respeitar a ordem canônica de locks: orders -> deliveries.
	preDelivery, preErr := s.queries.GetDeliveryByID(ctx, deliveryID)
	if preErr != nil {
		if errors.Is(preErr, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Entrega não encontrada")
		}
		return nil, domain.NewInternalError("Erro ao consultar entrega para atualização", preErr)
	}

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		orderRow, ordErr := q.GetOrderByIDForUpdate(ctx, preDelivery.OrderID)
		if ordErr != nil {
			return domain.NewInternalError("Erro ao bloquear pedido vinculado à entrega", ordErr)
		}

		delRow, err := q.GetDeliveryByIDForUpdate(ctx, deliveryID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Entrega não encontrada")
			}
			return domain.NewInternalError("Erro ao bloquear entrega para atualização", err)
		}

		if actorRole == domain.RoleEntregador {
			if !delRow.DriverID.Valid || uuid.UUID(delRow.DriverID.Bytes) != actorID {
				return domain.NewForbiddenError("Entregador só pode atualizar entregas atribuídas a ele")
			}
		}

		curStatus := domain.DeliveryStatus(delRow.Status)
		if valErr := domain.ValidateDeliveryTransition(curStatus, input.Status); valErr != nil {
			return valErr
		}
		if input.Status == domain.DeliveryStatusAssigned && !delRow.DriverID.Valid {
			return domain.NewValidationError("Use a operação de atribuição para vincular um entregador", map[string]any{
				"status": "atribuida exige um driver_id vinculado",
			})
		}

		dispatchedAt := delRow.DispatchedAt
		deliveredAt := delRow.DeliveredAt
		nextFailureReason := ""

		switch input.Status {
		case domain.DeliveryStatusOut:
			if !dispatchedAt.Valid {
				dispatchedAt = pgtype.Timestamptz{Time: now, Valid: true}
			}
		case domain.DeliveryStatusDelivered:
			if !dispatchedAt.Valid {
				dispatchedAt = pgtype.Timestamptz{Time: now, Valid: true}
			}
			deliveredAt = pgtype.Timestamptz{Time: now, Valid: true}
		case domain.DeliveryStatusFailed:
			nextFailureReason = failureReason
		}

		if _, err := q.UpdateDeliveryStatus(ctx, sqlc.UpdateDeliveryStatusParams{
			ID:            deliveryID,
			Status:        string(input.Status),
			FailureReason: nextFailureReason,
			DispatchedAt:  dispatchedAt,
			DeliveredAt:   deliveredAt,
		}); err != nil {
			return domain.NewInternalError("Erro ao atualizar status da entrega", err)
		}

		prevOrderStatus := domain.OrderStatus(orderRow.Status)
		orderType := domain.OrderType(orderRow.OrderType)
		payStatus := domain.PaymentStatus(orderRow.PaymentStatus)
		var targetOrderStatus *domain.OrderStatus

		switch input.Status {
		case domain.DeliveryStatusOut:
			if prevOrderStatus == domain.OrderStatusReady &&
				domain.CanTransitionOrderStatus(orderType, prevOrderStatus, domain.OrderStatusOutForDelivery) {
				st := domain.OrderStatusOutForDelivery
				targetOrderStatus = &st
			}
		case domain.DeliveryStatusDelivered:
			if domain.CanTransitionOrderStatus(orderType, prevOrderStatus, domain.OrderStatusDelivered) {
				st := domain.OrderStatusDelivered
				targetOrderStatus = &st
			}
			if payStatus == domain.PaymentStatusPending && orderRow.PaymentMethod != string(domain.PaymentMethodPixOnline) {
				payStatus = domain.PaymentStatusPaid
				if payErr := q.MarkNonPixPendingPaymentsPaidByOrderID(ctx, sqlc.MarkNonPixPendingPaymentsPaidByOrderIDParams{
					OrderID: orderRow.ID,
					PaidAt:  pgtype.Timestamptz{Time: now, Valid: true},
				}); payErr != nil {
					return domain.NewInternalError("Erro ao baixar pagamento na entrega", payErr)
				}
			}
		}

		if targetOrderStatus != nil || payStatus != domain.PaymentStatus(orderRow.PaymentStatus) {
			nextStatus := prevOrderStatus
			if targetOrderStatus != nil {
				nextStatus = *targetOrderStatus
			}
			savedOrd, updOrdErr := q.UpdateOrderState(ctx, sqlc.UpdateOrderStateParams{
				ID:                   orderRow.ID,
				Status:               string(nextStatus),
				PaymentStatus:        string(payStatus),
				ReservationExpiresAt: orderRow.ReservationExpiresAt,
				ConfirmedAt:          orderRow.ConfirmedAt,
				CancelledAt:          orderRow.CancelledAt,
				CancellationReason:   orderRow.CancellationReason,
			})
			if updOrdErr != nil {
				return domain.NewInternalError("Erro ao sincronizar status do pedido com a entrega", updOrdErr)
			}
			syncedEvent = &OrderUpdatedEvent{
				OrderID:        savedOrd.ID,
				OrderNumber:    savedOrd.OrderNumber,
				PreviousStatus: prevOrderStatus,
				Status:         domain.OrderStatus(savedOrd.Status),
				PaymentStatus:  domain.PaymentStatus(savedOrd.PaymentStatus),
				UpdatedAt:      savedOrd.UpdatedAt.UTC(),
			}
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	if syncedEvent != nil {
		s.publisher.PublishOrderUpdated(ctx, *syncedEvent)
	}

	row, err := s.queries.GetDeliveryByID(ctx, deliveryID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar entrega atualizada", err)
	}
	d, mapErr := mapSQLCGetDeliveryRow(row)
	if mapErr != nil {
		return nil, domain.NewInternalError("Erro ao decodificar entrega atualizada", mapErr)
	}
	return &d, nil
}

func validateDeliveryZoneFields(neighborhood, rawStart, rawEnd string, feeCents int64, estMinutes int) (string, string, error) {
	details := make(map[string]any)
	if utf8.RuneCountInString(neighborhood) < 2 {
		details["neighborhood"] = "bairro deve ter pelo menos 2 caracteres"
	}
	if feeCents < 0 {
		details["fee_cents"] = "taxa de entrega não pode ser negativa"
	}
	if estMinutes <= 0 {
		details["estimated_minutes"] = "tempo estimado deve ser maior que zero"
	}

	startTrim := strings.TrimSpace(rawStart)
	endTrim := strings.TrimSpace(rawEnd)
	var cepStart, cepEnd string

	switch {
	case startTrim == "" && endTrim == "":
	case startTrim == "" || endTrim == "":
		details["cep_range"] = "informe cep_start e cep_end juntos ou deixe ambos vazios"
	default:
		sDigits, errS := domain.NormalizeCEP(startTrim)
		eDigits, errE := domain.NormalizeCEP(endTrim)
		if errS != nil {
			details["cep_start"] = "cep_start deve conter exatamente 8 dígitos"
		}
		if errE != nil {
			details["cep_end"] = "cep_end deve conter exatamente 8 dígitos"
		}
		if errS == nil && errE == nil {
			if sDigits > eDigits {
				details["cep_range"] = "cep_start deve ser menor ou igual a cep_end"
			}
			cepStart = sDigits
			cepEnd = eDigits
		}
	}

	if len(details) > 0 {
		return "", "", domain.NewValidationError("Dados da zona de entrega inválidos", details)
	}
	return cepStart, cepEnd, nil
}

func mapSQLCDeliveryZone(row sqlc.DeliveryZone) domain.DeliveryZone {
	return domain.DeliveryZone{
		ID:               row.ID,
		Neighborhood:     row.Neighborhood,
		CEPStart:         row.CepStart,
		CEPEnd:           row.CepEnd,
		FeeCents:         row.FeeCents,
		EstimatedMinutes: int(row.EstimatedMinutes),
		Active:           row.Active,
		CreatedAt:        row.CreatedAt.UTC(),
		UpdatedAt:        row.UpdatedAt.UTC(),
	}
}

func mapSQLCDeliveryZones(rows []sqlc.DeliveryZone) []domain.DeliveryZone {
	out := make([]domain.DeliveryZone, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLCDeliveryZone(r))
	}
	return out
}

func mapSQLCGetDeliveryRow(r sqlc.GetDeliveryByIDRow) (domain.Delivery, error) {
	return buildDomainDelivery(
		r.ID, r.OrderID, r.OrderNumber, r.CustomerName, r.CustomerPhone,
		r.PaymentMethod, r.PaymentStatus, r.TotalCents, r.ChangeForCents,
		r.DriverID, r.DriverName, r.DeliveryZoneID, r.AddressSnapshot,
		r.Status, r.FeeCents, r.EstimatedMinutes, r.FailureReason,
		r.DispatchedAt, r.DeliveredAt, r.CreatedAt, r.UpdatedAt,
	)
}

func mapSQLCListDeliveryRow(r sqlc.ListDeliveriesRow) (domain.Delivery, error) {
	return buildDomainDelivery(
		r.ID, r.OrderID, r.OrderNumber, r.CustomerName, r.CustomerPhone,
		r.PaymentMethod, r.PaymentStatus, r.TotalCents, r.ChangeForCents,
		r.DriverID, r.DriverName, r.DeliveryZoneID, r.AddressSnapshot,
		r.Status, r.FeeCents, r.EstimatedMinutes, r.FailureReason,
		r.DispatchedAt, r.DeliveredAt, r.CreatedAt, r.UpdatedAt,
	)
}

func buildDomainDelivery(
	id, orderID uuid.UUID,
	orderNumber int64,
	customerName, customerPhone, paymentMethod, paymentStatus string,
	totalCents int64,
	changeForCents pgtype.Int8,
	driverID pgtype.UUID,
	driverName string,
	deliveryZoneID pgtype.UUID,
	addressSnapshot []byte,
	status string,
	feeCents int64,
	estimatedMinutes pgtype.Int4,
	failureReason string,
	dispatchedAt, deliveredAt pgtype.Timestamptz,
	createdAt, updatedAt time.Time,
) (domain.Delivery, error) {
	var addr domain.DeliveryAddress
	if len(addressSnapshot) > 0 {
		if err := json.Unmarshal(addressSnapshot, &addr); err != nil {
			return domain.Delivery{}, err
		}
	}

	var estPtr *int
	if estimatedMinutes.Valid {
		v := int(estimatedMinutes.Int32)
		estPtr = &v
	}

	return domain.Delivery{
		ID:               id,
		OrderID:          orderID,
		OrderNumber:      orderNumber,
		CustomerName:     customerName,
		CustomerPhone:    customerPhone,
		PaymentMethod:    domain.PaymentMethod(paymentMethod),
		PaymentStatus:    domain.PaymentStatus(paymentStatus),
		TotalCents:       totalCents,
		ChangeForCents:   pgInt8ToPtr(changeForCents),
		DriverID:         pgUUIDToPtr(driverID),
		DriverName:       driverName,
		DeliveryZoneID:   pgUUIDToPtr(deliveryZoneID),
		AddressSnapshot:  addr,
		Status:           domain.DeliveryStatus(status),
		FeeCents:         feeCents,
		EstimatedMinutes: estPtr,
		FailureReason:    failureReason,
		DispatchedAt:     pgTimestamptzToPtr(dispatchedAt),
		DeliveredAt:      pgTimestamptzToPtr(deliveredAt),
		CreatedAt:        createdAt.UTC(),
		UpdatedAt:        updatedAt.UTC(),
	}, nil
}

func mapSQLCDeliverySummary(row sqlc.Delivery) *domain.DeliverySummary {
	var estPtr *int
	if row.EstimatedMinutes.Valid {
		v := int(row.EstimatedMinutes.Int32)
		estPtr = &v
	}
	return &domain.DeliverySummary{
		ID:               row.ID,
		Status:           domain.DeliveryStatus(row.Status),
		DriverID:         pgUUIDToPtr(row.DriverID),
		FeeCents:         row.FeeCents,
		EstimatedMinutes: estPtr,
		DispatchedAt:     pgTimestamptzToPtr(row.DispatchedAt),
		DeliveredAt:      pgTimestamptzToPtr(row.DeliveredAt),
	}
}
