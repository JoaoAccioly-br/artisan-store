package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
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

const (
	defaultPixReservationTTL = 15 * time.Minute
	idempotencyKeyTTL        = 24 * time.Hour
	minIdempotencyKeyLen     = 8
	maxIdempotencyKeyLen     = 128
)

var errIdempotencyRace = errors.New("idempotency key race detected")

// OrderItemInput representa um item solicitado na criação de pedido público ou da loja.
type OrderItemInput struct {
	ProductVariantID uuid.UUID
	Quantity         int
	Notes            string
}

// CreatePublicOrderInput agrupa os dados de entrada do checkout público.
type CreatePublicOrderInput struct {
	Type            domain.OrderType
	CustomerName    string
	CustomerPhone   string
	CustomerEmail   string
	DeliveryAddress *domain.DeliveryAddress
	PaymentMethod   domain.PaymentMethod
	ChangeForCents  *int64
	Notes           string
	ScheduledFor    *time.Time
	Items           []OrderItemInput
}

// CreateAdminOrderInput agrupa os dados de entrada para pedidos criados no balcão/telefone/WhatsApp.
type CreateAdminOrderInput struct {
	Origin           domain.OrderOrigin
	Type             domain.OrderType
	CustomerID       *uuid.UUID
	CustomerName     string
	CustomerPhone    string
	CustomerEmail    string
	DeliveryAddress  *domain.DeliveryAddress
	PaymentMethod    domain.PaymentMethod
	ChangeForCents   *int64
	DeliveryFeeCents int64
	DiscountCents    int64
	Notes            string
	ScheduledFor     *time.Time
	Items            []OrderItemInput
}

// OrderListFilter define filtros administrativos de busca e paginação de pedidos.
type OrderListFilter struct {
	Status        *domain.OrderStatus
	Origin        *domain.OrderOrigin
	PaymentMethod *domain.PaymentMethod
	PaymentStatus *domain.PaymentStatus
	From          *time.Time
	To            *time.Time
}

// UpdateOrderStatusInput define a transição de status solicitada pelo painel da loja.
type UpdateOrderStatusInput struct {
	Status   domain.OrderStatus
	MarkPaid bool
}

// CancelOrderInput define motivo e ação de estoque para cancelamento no painel da loja.
type CancelOrderInput struct {
	Reason      string
	StockAction *domain.CancelStockAction
}

// OrderServiceConfig configura parâmetros padrão do serviço de pedidos.
type OrderServiceConfig struct {
	DefaultPixReservationTTL time.Duration
}

type orderTxRunner func(ctx context.Context, fn func(q sqlc.Querier) error) error

// OrderService concentra criação idempotente, reserva híbrida de estoque, máquina de estados e cancelamentos.
type OrderService struct {
	queries    sqlc.Querier
	runInTx    orderTxRunner
	publisher  OrderEventPublisher
	defaultTTL time.Duration
	log        *slog.Logger
	nowFunc    func() time.Time
}

// NewOrderService cria uma instância de OrderService validando suas dependências.
func NewOrderService(
	pool *pgxpool.Pool,
	publisher OrderEventPublisher,
	cfg OrderServiceConfig,
	log *slog.Logger,
) (*OrderService, error) {
	if pool == nil {
		return nil, errors.New("order service requires database pool")
	}
	return newOrderServiceWithQuerier(
		sqlc.New(pool),
		func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return repository.WithTx(ctx, pool, func(q *sqlc.Queries) error {
				return fn(q)
			})
		},
		publisher,
		cfg,
		log,
	), nil
}

func newOrderServiceWithQuerier(
	queries sqlc.Querier,
	runInTx orderTxRunner,
	publisher OrderEventPublisher,
	cfg OrderServiceConfig,
	log *slog.Logger,
) *OrderService {
	if publisher == nil {
		publisher = noopOrderEventPublisher{}
	}
	if log == nil {
		log = slog.Default()
	}
	ttl := cfg.DefaultPixReservationTTL
	if ttl <= 0 {
		ttl = defaultPixReservationTTL
	}
	return &OrderService{
		queries:    queries,
		runInTx:    runInTx,
		publisher:  publisher,
		defaultTTL: ttl,
		log:        log,
		nowFunc:    time.Now,
	}
}

// CreatePublicOrder cria um pedido da loja online com idempotência, validação de horário,
// precificação no servidor, snapshot de custo e reserva híbrida de estoque.
// Retorna (order, true, nil) quando ocorre replay idempotente de uma requisição já processada.
func (s *OrderService) CreatePublicOrder(ctx context.Context, idempotencyKey string, input CreatePublicOrderInput) (*domain.Order, bool, error) {
	key := strings.TrimSpace(idempotencyKey)
	if len(key) < minIdempotencyKeyLen || len(key) > maxIdempotencyKeyLen {
		return nil, false, domain.NewValidationError(
			fmt.Sprintf("Header Idempotency-Key deve ter entre %d e %d caracteres", minIdempotencyKeyLen, maxIdempotencyKeyLen),
			map[string]any{"Idempotency-Key": "chave de idempotência ausente ou inválida"},
		)
	}

	normalizedAddr, err := validateOrderCommonInput(
		input.Type,
		input.CustomerName,
		input.CustomerPhone,
		true,
		input.CustomerEmail,
		input.DeliveryAddress,
		input.PaymentMethod,
		input.ChangeForCents,
		input.Items,
	)
	if err != nil {
		return nil, false, err
	}

	now := s.nowFunc().UTC()
	if input.ScheduledFor != nil && !input.ScheduledFor.UTC().After(now) {
		return nil, false, domain.NewValidationError("Data de agendamento deve ser futura", map[string]any{
			"scheduled_for": "informe uma data/hora posterior ao instante atual",
		})
	}

	reqHash, err := hashPublicOrderRequest(input, normalizedAddr)
	if err != nil {
		return nil, false, domain.NewInternalError("Erro ao gerar hash de idempotência do pedido", err)
	}

	// Leitura rápida de idempotência antes de adquirir qualquer lock de estoque.
	existingOrder, found, err := s.lookupIdempotencyReplay(ctx, key, reqHash, now)
	if err != nil {
		return nil, false, err
	}
	if found {
		return existingOrder, true, nil
	}

	var created domain.Order
	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		if _, delErr := q.DeleteExpiredOrderIdempotencyKey(ctx, sqlc.DeleteExpiredOrderIdempotencyKeyParams{
			IdempotencyKey: key,
			ExpiresAt:      now,
		}); delErr != nil {
			return domain.NewInternalError("Erro ao limpar chave de idempotência expirada", delErr)
		}

		settingsRow, setErr := q.GetStoreSettings(ctx)
		if setErr != nil {
			if errors.Is(setErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Configurações da loja não encontradas")
			}
			return domain.NewInternalError("Erro ao carregar configurações da loja", setErr)
		}
		settings, mapErr := mapStoreSettings(settingsRow)
		if mapErr != nil {
			return domain.NewInternalError("Erro ao decodificar configurações da loja", mapErr)
		}

		if !isPaymentMethodAccepted(settings.AcceptedPaymentMethods, input.PaymentMethod) {
			return domain.NewValidationError("Forma de pagamento não aceita pela loja", map[string]any{
				"payment_method": "forma de pagamento desabilitada nas configurações da loja",
			})
		}

		if !settings.IsOpenAt(now) {
			if input.ScheduledFor == nil {
				return domain.NewStoreClosedError("A loja está fechada agora para pedidos imediatos", settings.AllowScheduling)
			}
			if !settings.AllowScheduling {
				return domain.NewStoreClosedError("A loja está fechada e não está aceitando agendamentos", false)
			}
		}

		pixTTL := s.defaultTTL
		if settings.PixReservationTTLMinutes > 0 {
			pixTTL = time.Duration(settings.PixReservationTTLMinutes) * time.Minute
		}

		order, createErr := s.createOrderInTx(ctx, q, createOrderTxParams{
			Origin:          domain.OrderOriginWeb,
			Type:            input.Type,
			CustomerName:    strings.TrimSpace(input.CustomerName),
			CustomerPhone:   strings.TrimSpace(input.CustomerPhone),
			CustomerEmail:   strings.TrimSpace(input.CustomerEmail),
			DeliveryAddress: normalizedAddr,
			PaymentMethod:   input.PaymentMethod,
			ChangeForCents:  input.ChangeForCents,
			Notes:           strings.TrimSpace(input.Notes),
			ScheduledFor:    input.ScheduledFor,
			Items:           input.Items,
			RequireOnline:   true,
			PixTTL:          pixTTL,
			Now:             now,
		})
		if createErr != nil {
			return createErr
		}

		if _, idempErr := q.CreateOrderIdempotencyKey(ctx, sqlc.CreateOrderIdempotencyKeyParams{
			IdempotencyKey: key,
			RequestHash:    reqHash,
			OrderID:        order.ID,
			ExpiresAt:      now.Add(idempotencyKeyTTL),
		}); idempErr != nil {
			if errors.Is(idempErr, pgx.ErrNoRows) {
				return errIdempotencyRace
			}
			return domain.NewInternalError("Erro ao registrar chave de idempotência", idempErr)
		}

		created = order
		return nil
	})
	if txErr != nil {
		if errors.Is(txErr, errIdempotencyRace) {
			replayedOrder, replayFound, replayErr := s.lookupIdempotencyReplay(ctx, key, reqHash, now)
			if replayErr != nil {
				return nil, false, replayErr
			}
			if replayFound {
				return replayedOrder, true, nil
			}
			return nil, false, domain.NewIdempotencyConflictError("Conflito ao processar chave de idempotência concorrente")
		}
		return nil, false, txErr
	}

	s.publishOrderCreated(ctx, created)
	return &created, false, nil
}

// CreateAdminOrder cria um pedido interno (balcão, telefone ou WhatsApp) com reserva de estoque.
func (s *OrderService) CreateAdminOrder(ctx context.Context, actorID uuid.UUID, input CreateAdminOrderInput) (*domain.Order, error) {
	if !input.Origin.IsAdminOrigin() {
		return nil, domain.NewValidationError("Origem inválida para criação administrativa de pedido", map[string]any{
			"origin": "deve ser balcao, telefone ou whatsapp",
		})
	}
	if input.DeliveryFeeCents < 0 || input.DiscountCents < 0 {
		details := make(map[string]any)
		if input.DeliveryFeeCents < 0 {
			details["delivery_fee_cents"] = "não pode ser negativo"
		}
		if input.DiscountCents < 0 {
			details["discount_cents"] = "não pode ser negativo"
		}
		return nil, domain.NewValidationError("Valores financeiros inválidos", details)
	}

	normalizedAddr, err := validateOrderCommonInput(
		input.Type,
		input.CustomerName,
		input.CustomerPhone,
		false,
		input.CustomerEmail,
		input.DeliveryAddress,
		input.PaymentMethod,
		input.ChangeForCents,
		input.Items,
	)
	if err != nil {
		return nil, err
	}

	now := s.nowFunc().UTC()
	var created domain.Order
	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		pixTTL := s.defaultTTL
		if settingsRow, setErr := q.GetStoreSettings(ctx); setErr == nil {
			if settingsRow.PixReservationTtlMinutes > 0 {
				pixTTL = time.Duration(settingsRow.PixReservationTtlMinutes) * time.Minute
			}
		}

		order, createErr := s.createOrderInTx(ctx, q, createOrderTxParams{
			Origin:           input.Origin,
			Type:             input.Type,
			CustomerID:       input.CustomerID,
			CustomerName:     strings.TrimSpace(input.CustomerName),
			CustomerPhone:    strings.TrimSpace(input.CustomerPhone),
			CustomerEmail:    strings.TrimSpace(input.CustomerEmail),
			DeliveryAddress:  normalizedAddr,
			PaymentMethod:    input.PaymentMethod,
			ChangeForCents:   input.ChangeForCents,
			DeliveryFeeCents: input.DeliveryFeeCents,
			DiscountCents:    input.DiscountCents,
			Notes:            strings.TrimSpace(input.Notes),
			ScheduledFor:     input.ScheduledFor,
			Items:            input.Items,
			CreatedBy:        &actorID,
			RequireOnline:    false,
			PixTTL:           pixTTL,
			Now:              now,
		})
		if createErr != nil {
			return createErr
		}
		created = order
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	s.publishOrderCreated(ctx, created)
	return &created, nil
}

// GetPublicOrder retorna os detalhes públicos do pedido validando o public_token em tempo constante.
func (s *OrderService) GetPublicOrder(ctx context.Context, orderID uuid.UUID, token string) (*domain.Order, error) {
	trimmedToken := strings.TrimSpace(token)
	if trimmedToken == "" {
		return nil, domain.NewForbiddenError("Token de acompanhamento inválido")
	}

	orderRow, err := s.queries.GetOrderByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Pedido não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar pedido", err)
	}

	if !domain.VerifyPublicToken(orderRow.PublicToken, trimmedToken) {
		return nil, domain.NewForbiddenError("Token de acompanhamento inválido")
	}

	itemRows, err := s.queries.ListOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar itens do pedido", err)
	}

	order, mapErr := mapSQLCOrder(orderRow, itemRows, nil)
	if mapErr != nil {
		return nil, domain.NewInternalError("Erro ao decodificar pedido", mapErr)
	}
	return &order, nil
}

// ListOrders lista pedidos administrativos paginados com filtros opcionais.
func (s *OrderService) ListOrders(ctx context.Context, filter OrderListFilter, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	details := make(map[string]any)
	var statusParam, originParam, methodParam, payStatusParam pgtype.Text
	if filter.Status != nil {
		if !filter.Status.IsValid() {
			details["status"] = "status de pedido inválido"
		} else {
			statusParam = pgtype.Text{String: string(*filter.Status), Valid: true}
		}
	}
	if filter.Origin != nil {
		if !filter.Origin.IsValid() {
			details["origin"] = "origem de pedido inválida"
		} else {
			originParam = pgtype.Text{String: string(*filter.Origin), Valid: true}
		}
	}
	if filter.PaymentMethod != nil {
		if !filter.PaymentMethod.IsValid() {
			details["payment_method"] = "forma de pagamento inválida"
		} else {
			methodParam = pgtype.Text{String: string(*filter.PaymentMethod), Valid: true}
		}
	}
	if filter.PaymentStatus != nil {
		if !filter.PaymentStatus.IsValid() {
			details["payment_status"] = "status de pagamento inválido"
		} else {
			payStatusParam = pgtype.Text{String: string(*filter.PaymentStatus), Valid: true}
		}
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		details["from"] = "data inicial deve ser anterior ou igual à data final"
	}
	if len(details) > 0 {
		return nil, domain.PaginationMeta{}, domain.NewValidationError("Filtros inválidos para listagem de pedidos", details)
	}

	fromParam := toPGTypeTimestamptz(filter.From)
	toParam := toPGTypeTimestamptz(filter.To)

	total, err := s.queries.CountOrdersByFilter(ctx, sqlc.CountOrdersByFilterParams{
		Status:        statusParam,
		Origin:        originParam,
		PaymentMethod: methodParam,
		PaymentStatus: payStatusParam,
		FromAt:        fromParam,
		ToAt:          toParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar pedidos", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListOrders(ctx, sqlc.ListOrdersParams{
		Status:        statusParam,
		Origin:        originParam,
		PaymentMethod: methodParam,
		PaymentStatus: payStatusParam,
		FromAt:        fromParam,
		ToAt:          toParam,
		Offset:        offset,
		Limit:         int32(pageSize),
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar pedidos", err)
	}

	orderIDs := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		orderIDs = append(orderIDs, r.ID)
	}

	itemsByOrder := make(map[uuid.UUID][]sqlc.OrderItem, len(rows))
	if len(orderIDs) > 0 {
		itemRows, itemsErr := s.queries.ListOrderItemsByOrderIDs(ctx, orderIDs)
		if itemsErr != nil {
			return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao carregar itens dos pedidos", itemsErr)
		}
		for _, it := range itemRows {
			itemsByOrder[it.OrderID] = append(itemsByOrder[it.OrderID], it)
		}
	}

	orders := make([]domain.Order, 0, len(rows))
	for _, r := range rows {
		o, mapErr := mapSQLCOrder(r, itemsByOrder[r.ID], nil)
		if mapErr != nil {
			return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao decodificar pedido", mapErr)
		}
		orders = append(orders, o)
	}
	return orders, domain.NewPaginationMeta(page, pageSize, total), nil
}

// GetOrder busca detalhes administrativos completos de um pedido por ID.
func (s *OrderService) GetOrder(ctx context.Context, orderID uuid.UUID) (*domain.Order, error) {
	orderRow, err := s.queries.GetOrderByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Pedido não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar pedido", err)
	}

	itemRows, err := s.queries.ListOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar itens do pedido", err)
	}

	order, mapErr := mapSQLCOrder(orderRow, itemRows, nil)
	if mapErr != nil {
		return nil, domain.NewInternalError("Erro ao decodificar pedido", mapErr)
	}
	return &order, nil
}

// UpdateOrderStatus avança o status de um pedido respeitando a máquina de estados,
// convertendo reservas em baixa efetiva em `confirmado` e emitindo alertas de estoque mínimo e SSE.
func (s *OrderService) UpdateOrderStatus(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input UpdateOrderStatusInput) (*domain.Order, error) {
	if !input.Status.IsValid() {
		return nil, domain.NewValidationError("Status de destino inválido", map[string]any{
			"status": "status desconhecido",
		})
	}
	if input.Status == domain.OrderStatusCancelled {
		return nil, domain.NewValidationError("Para cancelar um pedido utilize a operação de cancelamento", map[string]any{
			"status": "cancelado deve ser processado via /cancel",
		})
	}

	now := s.nowFunc().UTC()
	var (
		prevStatus domain.OrderStatus
		updated    domain.Order
		alerts     []domain.StockAlert
	)

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		orderRow, getErr := q.GetOrderByIDForUpdate(ctx, orderID)
		if getErr != nil {
			if errors.Is(getErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Pedido não encontrado")
			}
			return domain.NewInternalError("Erro ao bloquear pedido para atualização", getErr)
		}

		prevStatus = domain.OrderStatus(orderRow.Status)
		orderType := domain.OrderType(orderRow.OrderType)
		if valErr := domain.ValidateOrderTransition(orderType, prevStatus, input.Status); valErr != nil {
			return valErr
		}

		payStatus := domain.PaymentStatus(orderRow.PaymentStatus)
		confirmedAt := orderRow.ConfirmedAt
		resExpiresAt := orderRow.ReservationExpiresAt

		if input.Status == domain.OrderStatusConfirmed {
			committedAlerts, commitErr := commitOrderReservationsTx(ctx, q, orderRow, &actorID)
			if commitErr != nil {
				return commitErr
			}
			alerts = committedAlerts
			resExpiresAt = pgtype.Timestamptz{}
			confirmedAt = pgtype.Timestamptz{Time: now, Valid: true}
			if orderRow.PaymentMethod == string(domain.PaymentMethodPixOnline) || input.MarkPaid {
				payStatus = domain.PaymentStatusPaid
			}
		} else if (input.Status == domain.OrderStatusDelivered || input.Status == domain.OrderStatusPickedUp || input.MarkPaid) &&
			payStatus == domain.PaymentStatusPending {
			payStatus = domain.PaymentStatusPaid
		}

		savedRow, updErr := q.UpdateOrderState(ctx, sqlc.UpdateOrderStateParams{
			ID:                   orderID,
			Status:               string(input.Status),
			PaymentStatus:        string(payStatus),
			ReservationExpiresAt: resExpiresAt,
			ConfirmedAt:          confirmedAt,
			CancelledAt:          orderRow.CancelledAt,
			CancellationReason:   orderRow.CancellationReason,
		})
		if updErr != nil {
			return domain.NewInternalError("Erro ao atualizar status do pedido", updErr)
		}

		itemRows, itemsErr := q.ListOrderItemsByOrderID(ctx, orderID)
		if itemsErr != nil {
			return domain.NewInternalError("Erro ao carregar itens do pedido", itemsErr)
		}

		mapped, mapErr := mapSQLCOrder(savedRow, itemRows, alerts)
		if mapErr != nil {
			return domain.NewInternalError("Erro ao decodificar pedido atualizado", mapErr)
		}
		updated = mapped
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	s.publisher.PublishOrderUpdated(ctx, OrderUpdatedEvent{
		OrderID:        updated.ID,
		OrderNumber:    updated.OrderNumber,
		PreviousStatus: prevStatus,
		Status:         updated.Status,
		PaymentStatus:  updated.PaymentStatus,
		UpdatedAt:      updated.UpdatedAt,
	})
	if len(alerts) > 0 {
		idCopy := updated.ID
		s.publisher.PublishStockLow(ctx, StockLowEvent{
			OrderID: &idCopy,
			Alerts:  alerts,
		})
	}

	return &updated, nil
}

// CancelOrder cancela um pedido não terminal liberando reservas (se novo) ou estornando/registrando perda (se pós-confirmado).
func (s *OrderService) CancelOrder(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, input CancelOrderInput) (*domain.Order, error) {
	if input.StockAction != nil && !input.StockAction.IsValid() {
		return nil, domain.NewValidationError("Ação de estoque inválida no cancelamento", map[string]any{
			"stock_action": "deve ser restock ou loss",
		})
	}

	now := s.nowFunc().UTC()
	reason := strings.TrimSpace(input.Reason)
	var (
		prevStatus domain.OrderStatus
		updated    domain.Order
	)

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		orderRow, getErr := q.GetOrderByIDForUpdate(ctx, orderID)
		if getErr != nil {
			if errors.Is(getErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Pedido não encontrado")
			}
			return domain.NewInternalError("Erro ao bloquear pedido para cancelamento", getErr)
		}

		prevStatus = domain.OrderStatus(orderRow.Status)
		orderType := domain.OrderType(orderRow.OrderType)
		if valErr := domain.ValidateOrderTransition(orderType, prevStatus, domain.OrderStatusCancelled); valErr != nil {
			return valErr
		}

		action, actErr := domain.ResolveCancelStockAction(prevStatus, input.StockAction)
		if actErr != nil {
			return actErr
		}

		if prevStatus == domain.OrderStatusNew {
			if relErr := releaseOrderReservationsTx(ctx, q, orderID); relErr != nil {
				return relErr
			}
		} else {
			if postErr := handleConfirmedOrderCancellationStockTx(ctx, q, orderRow, action, &actorID); postErr != nil {
				return postErr
			}
		}

		payStatus := domain.PaymentStatus(orderRow.PaymentStatus)
		if payStatus == domain.PaymentStatusPaid {
			payStatus = domain.PaymentStatusRefunded
		}

		savedRow, updErr := q.UpdateOrderState(ctx, sqlc.UpdateOrderStateParams{
			ID:                   orderID,
			Status:               string(domain.OrderStatusCancelled),
			PaymentStatus:        string(payStatus),
			ReservationExpiresAt: pgtype.Timestamptz{},
			ConfirmedAt:          orderRow.ConfirmedAt,
			CancelledAt:          pgtype.Timestamptz{Time: now, Valid: true},
			CancellationReason:   reason,
		})
		if updErr != nil {
			return domain.NewInternalError("Erro ao salvar cancelamento do pedido", updErr)
		}

		itemRows, itemsErr := q.ListOrderItemsByOrderID(ctx, orderID)
		if itemsErr != nil {
			return domain.NewInternalError("Erro ao carregar itens do pedido", itemsErr)
		}

		mapped, mapErr := mapSQLCOrder(savedRow, itemRows, nil)
		if mapErr != nil {
			return domain.NewInternalError("Erro ao decodificar pedido cancelado", mapErr)
		}
		updated = mapped
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	s.publisher.PublishOrderUpdated(ctx, OrderUpdatedEvent{
		OrderID:        updated.ID,
		OrderNumber:    updated.OrderNumber,
		PreviousStatus: prevStatus,
		Status:         updated.Status,
		PaymentStatus:  updated.PaymentStatus,
		UpdatedAt:      updated.UpdatedAt,
	})

	return &updated, nil
}

func (s *OrderService) lookupIdempotencyReplay(ctx context.Context, key, reqHash string, now time.Time) (*domain.Order, bool, error) {
	row, err := s.queries.GetOrderIdempotencyKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, domain.NewInternalError("Erro ao consultar chave de idempotência", err)
	}
	if !row.ExpiresAt.After(now) {
		return nil, false, nil
	}
	if row.RequestHash != reqHash {
		return nil, false, domain.NewIdempotencyConflictError("Idempotency-Key já utilizada para outro pedido")
	}

	orderRow, err := s.queries.GetOrderByID(ctx, row.OrderID)
	if err != nil {
		return nil, false, domain.NewInternalError("Erro ao recuperar pedido idempotente", err)
	}
	itemRows, err := s.queries.ListOrderItemsByOrderID(ctx, row.OrderID)
	if err != nil {
		return nil, false, domain.NewInternalError("Erro ao recuperar itens do pedido idempotente", err)
	}
	order, mapErr := mapSQLCOrder(orderRow, itemRows, nil)
	if mapErr != nil {
		return nil, false, domain.NewInternalError("Erro ao decodificar pedido idempotente", mapErr)
	}
	return &order, true, nil
}

type createOrderTxParams struct {
	Origin           domain.OrderOrigin
	Type             domain.OrderType
	CustomerID       *uuid.UUID
	CustomerName     string
	CustomerPhone    string
	CustomerEmail    string
	DeliveryAddress  *domain.DeliveryAddress
	PaymentMethod    domain.PaymentMethod
	ChangeForCents   *int64
	DeliveryFeeCents int64
	DiscountCents    int64
	Notes            string
	ScheduledFor     *time.Time
	Items            []OrderItemInput
	CreatedBy        *uuid.UUID
	RequireOnline    bool
	PixTTL           time.Duration
	Now              time.Time
}

func (s *OrderService) createOrderInTx(ctx context.Context, q sqlc.Querier, p createOrderTxParams) (domain.Order, error) {
	variantQtyTotals := make(map[uuid.UUID]int, len(p.Items))
	variantIDs := make([]uuid.UUID, 0, len(p.Items))
	for _, it := range p.Items {
		if _, seen := variantQtyTotals[it.ProductVariantID]; !seen {
			variantIDs = append(variantIDs, it.ProductVariantID)
		}
		if int64(variantQtyTotals[it.ProductVariantID])+int64(it.Quantity) > math.MaxInt32 {
			return domain.Order{}, domain.NewValidationError("Quantidade total por variante excede o limite suportado", nil)
		}
		variantQtyTotals[it.ProductVariantID] += it.Quantity
	}
	sortUUIDsAsc(variantIDs)

	// Ordem canônica de locks (ADR-004): products -> product_variants ASC -> recipes -> materials ASC.
	productIDs, err := q.ListProductIDsByVariantIDs(ctx, variantIDs)
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao identificar produtos das variações", err)
	}
	if len(productIDs) == 0 {
		return domain.Order{}, domain.NewNotFoundError("Variante de produto não encontrada")
	}
	sortUUIDsAsc(productIDs)

	productRows, err := q.ListProductsByIDsForKeyShare(ctx, productIDs)
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao bloquear produtos do pedido", err)
	}
	productMap := make(map[uuid.UUID]sqlc.Product, len(productRows))
	for _, pr := range productRows {
		productMap[pr.ID] = pr
	}

	variantRows, err := q.ListProductVariantsByIDsForUpdate(ctx, variantIDs)
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao bloquear variações do pedido", err)
	}
	variantMap := make(map[uuid.UUID]sqlc.ProductVariant, len(variantRows))
	for _, vr := range variantRows {
		variantMap[vr.ID] = vr
	}

	for _, vid := range variantIDs {
		vr, ok := variantMap[vid]
		if !ok {
			return domain.Order{}, domain.NewNotFoundError(fmt.Sprintf("Variante %s não encontrada", vid))
		}
		pr, pOk := productMap[vr.ProductID]
		if !pOk {
			return domain.Order{}, domain.NewNotFoundError("Produto da variante não encontrado")
		}
		if !pr.Active || !vr.Active {
			return domain.Order{}, domain.NewConflictError(fmt.Sprintf("Produto ou variante %q está inativo para venda", pr.Name))
		}
		if p.RequireOnline && !pr.AvailableOnline {
			return domain.Order{}, domain.NewConflictError(fmt.Sprintf("Produto %q não está disponível na loja online", pr.Name))
		}
	}

	recipeRows, err := q.ListRecipesByVariantIDsForKeyShare(ctx, variantIDs)
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao consultar fichas técnicas das variações", err)
	}
	recipeByVariant := make(map[uuid.UUID]sqlc.Recipe, len(recipeRows))
	recipeIDs := make([]uuid.UUID, 0, len(recipeRows))
	for _, r := range recipeRows {
		recipeByVariant[r.ProductVariantID] = r
		recipeIDs = append(recipeIDs, r.ID)
	}

	recipeItemsByRecipe := make(map[uuid.UUID][]sqlc.ListRecipeItemsByRecipeIDsRow, len(recipeIDs))
	if len(recipeIDs) > 0 {
		riRows, riErr := q.ListRecipeItemsByRecipeIDs(ctx, recipeIDs)
		if riErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao carregar insumos das fichas técnicas", riErr)
		}
		for _, ri := range riRows {
			recipeItemsByRecipe[ri.RecipeID] = append(recipeItemsByRecipe[ri.RecipeID], ri)
		}
	}

	materialReqs := make(map[uuid.UUID]int64)
	materialIDs := make([]uuid.UUID, 0)
	seenMaterials := make(map[uuid.UUID]struct{})

	for _, vid := range variantIDs {
		vr := variantMap[vid]
		pr := productMap[vr.ProductID]
		if pr.ServiceType != string(domain.ServiceTypeMadeToOrder) {
			continue
		}
		rec, hasRec := recipeByVariant[vid]
		riRows := recipeItemsByRecipe[rec.ID]
		if !hasRec || len(riRows) == 0 {
			return domain.Order{}, domain.NewConflictError(fmt.Sprintf("Produto sob encomenda %q não possui ficha técnica cadastrada", pr.Name))
		}
		totalQty := variantQtyTotals[vid]
		for _, ri := range riRows {
			reqMilli, calcErr := domain.CalculateBatchMaterialConsumptionMilli(ri.QuantityMilli, totalQty, int(rec.YieldUnits))
			if calcErr != nil {
				return domain.Order{}, calcErr
			}
			if materialReqs[ri.MaterialID] > math.MaxInt64-reqMilli {
				return domain.Order{}, domain.NewValidationError("Consumo total de insumo excede o limite suportado", nil)
			}
			materialReqs[ri.MaterialID] += reqMilli
			if _, seen := seenMaterials[ri.MaterialID]; !seen {
				seenMaterials[ri.MaterialID] = struct{}{}
				materialIDs = append(materialIDs, ri.MaterialID)
			}
		}
	}
	sortUUIDsAsc(materialIDs)

	materialMap := make(map[uuid.UUID]domain.Material, len(materialIDs))
	if len(materialIDs) > 0 {
		matRows, matErr := q.ListMaterialsByIDsForUpdate(ctx, materialIDs)
		if matErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao bloquear materiais da receita", matErr)
		}
		for _, mr := range matRows {
			materialMap[mr.ID] = mapSQLCMaterial(mr)
		}
	}

	shortages := make([]map[string]any, 0)
	for _, vid := range variantIDs {
		vr := variantMap[vid]
		pr := productMap[vr.ProductID]
		if pr.ServiceType != string(domain.ServiceTypeReadyStock) {
			continue
		}
		qty := variantQtyTotals[vid]
		avail := int64(vr.CurrentStock - vr.ReservedStock)
		if avail < int64(qty) {
			shortages = append(shortages, map[string]any{
				"target_type": string(domain.StockTargetProductVariant),
				"target_id":   vr.ID.String(),
				"name":        fmt.Sprintf("%s — %s", pr.Name, vr.Name),
				"requested":   qty,
				"available":   maxInt64(avail, 0),
			})
		}
	}

	for _, mid := range materialIDs {
		reqMilli := materialReqs[mid]
		mat, ok := materialMap[mid]
		if !ok {
			return domain.Order{}, domain.NewConflictError("Insumo da ficha técnica não encontrado")
		}
		if !mat.Active {
			return domain.Order{}, domain.NewConflictError(fmt.Sprintf("Insumo %q está inativo para reserva", mat.Name))
		}
		avail := mat.AvailableStockMilli()
		if avail < reqMilli {
			shortages = append(shortages, map[string]any{
				"target_type":     string(domain.StockTargetMaterial),
				"target_id":       mat.ID.String(),
				"name":            mat.Name,
				"base_unit":       string(mat.BaseUnit),
				"required_milli":  reqMilli,
				"available_milli": avail,
			})
		}
	}

	if len(shortages) > 0 {
		return domain.Order{}, domain.NewInsufficientStockError("Estoque insuficiente para os itens solicitados", shortages)
	}

	// Calcula custo unitário snapshot por variante (usando custos atualizados dos materiais quando travados).
	unitCostByVariant := make(map[uuid.UUID]int64, len(variantIDs))
	for _, vid := range variantIDs {
		rec, hasRec := recipeByVariant[vid]
		if !hasRec {
			unitCostByVariant[vid] = 0
			continue
		}
		riRows := recipeItemsByRecipe[rec.ID]
		if len(riRows) == 0 {
			unitCostByVariant[vid] = 0
			continue
		}
		domainItems := make([]domain.RecipeItem, 0, len(riRows))
		for _, ri := range riRows {
			avgMicro := ri.MaterialAvgCostMicroCents
			if lockedMat, ok := materialMap[ri.MaterialID]; ok {
				avgMicro = lockedMat.AvgCostMicroCents
			}
			domainItems = append(domainItems, domain.RecipeItem{
				ID:                ri.ID,
				RecipeID:          ri.RecipeID,
				MaterialID:        ri.MaterialID,
				QuantityMilli:     ri.QuantityMilli,
				AvgCostMicroCents: avgMicro,
			})
		}
		unitCost, costErr := domain.CalculateRecipeUnitCostCents(domainItems, int(rec.YieldUnits))
		if costErr != nil {
			return domain.Order{}, costErr
		}
		unitCostByVariant[vid] = unitCost
	}

	var subtotalCents int64
	for _, it := range p.Items {
		vr := variantMap[it.ProductVariantID]
		if vr.PriceCents > 0 && int64(it.Quantity) > (math.MaxInt64-subtotalCents)/vr.PriceCents {
			return domain.Order{}, domain.NewValidationError("Valor total do pedido excede o limite suportado", nil)
		}
		subtotalCents += vr.PriceCents * int64(it.Quantity)
	}

	totalCents := subtotalCents + p.DeliveryFeeCents - p.DiscountCents
	if totalCents < 0 {
		return domain.Order{}, domain.NewValidationError("Desconto não pode exceder o subtotal somado à taxa de entrega", map[string]any{
			"discount_cents": "desconto excede o valor do pedido",
		})
	}

	if payErr := domain.ValidateOrderPaymentMethod(p.Type, p.PaymentMethod, p.ChangeForCents, totalCents); payErr != nil {
		return domain.Order{}, payErr
	}

	orderID, err := uuid.NewV7()
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao gerar identificador do pedido", err)
	}
	publicToken, err := domain.GeneratePublicToken()
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao gerar token público do pedido", err)
	}

	var addrBytes []byte
	if p.DeliveryAddress != nil {
		addrBytes, err = json.Marshal(p.DeliveryAddress)
		if err != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao serializar endereço de entrega", err)
		}
	}

	var resExpiresAt pgtype.Timestamptz
	if p.PaymentMethod == domain.PaymentMethodPixOnline {
		resExpiresAt = pgtype.Timestamptz{Time: p.Now.Add(p.PixTTL), Valid: true}
	}

	orderRow, err := q.CreateOrder(ctx, sqlc.CreateOrderParams{
		ID:                   orderID,
		PublicToken:          publicToken,
		CustomerID:           toPGTypeUUID(p.CustomerID),
		CustomerName:         p.CustomerName,
		CustomerPhone:        p.CustomerPhone,
		CustomerEmail:        p.CustomerEmail,
		DeliveryAddress:      addrBytes,
		Origin:               string(p.Origin),
		OrderType:            string(p.Type),
		Status:               string(domain.OrderStatusNew),
		SubtotalCents:        subtotalCents,
		DeliveryFeeCents:     p.DeliveryFeeCents,
		DiscountCents:        p.DiscountCents,
		TotalCents:           totalCents,
		PaymentMethod:        string(p.PaymentMethod),
		ChangeForCents:       toPGTypeInt8(p.ChangeForCents),
		PaymentStatus:        string(domain.PaymentStatusPending),
		Notes:                p.Notes,
		CancellationReason:   "",
		ScheduledFor:         toPGTypeTimestamptz(p.ScheduledFor),
		ReservationExpiresAt: resExpiresAt,
		CreatedBy:            toPGTypeUUID(p.CreatedBy),
	})
	if err != nil {
		return domain.Order{}, domain.NewInternalError("Erro ao persistir pedido", err)
	}

	createdItems := make([]sqlc.OrderItem, 0, len(p.Items))
	for _, it := range p.Items {
		vr := variantMap[it.ProductVariantID]
		pr := productMap[vr.ProductID]
		itemID, itemIDErr := uuid.NewV7()
		if itemIDErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao gerar identificador do item do pedido", itemIDErr)
		}
		itemRow, itemErr := q.CreateOrderItem(ctx, sqlc.CreateOrderItemParams{
			ID:                    itemID,
			OrderID:               orderID,
			ProductID:             pr.ID,
			ProductVariantID:      vr.ID,
			ProductNameSnapshot:   pr.Name,
			VariantNameSnapshot:   vr.Name,
			ServiceTypeSnapshot:   pr.ServiceType,
			PriceSnapshotCents:    vr.PriceCents,
			UnitCostSnapshotCents: unitCostByVariant[vr.ID],
			Quantity:              int32(it.Quantity),
			Notes:                 strings.TrimSpace(it.Notes),
		})
		if itemErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao persistir item do pedido", itemErr)
		}
		createdItems = append(createdItems, itemRow)
	}

	// Aplica reservas em product_variants (id ASC) e materials (id ASC).
	for _, vid := range variantIDs {
		vr := variantMap[vid]
		pr := productMap[vr.ProductID]
		if pr.ServiceType != string(domain.ServiceTypeReadyStock) {
			continue
		}
		qty := variantQtyTotals[vid]
		newReserved := vr.ReservedStock + int32(qty)
		if _, updErr := q.UpdateProductVariantStockBalances(ctx, sqlc.UpdateProductVariantStockBalancesParams{
			ID:            vr.ID,
			CurrentStock:  vr.CurrentStock,
			ReservedStock: newReserved,
		}); updErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao reservar estoque da variante", updErr)
		}

		resID, resIDErr := uuid.NewV7()
		if resIDErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao gerar identificador da reserva de variante", resIDErr)
		}
		if _, resErr := q.CreateOrderStockReservation(ctx, sqlc.CreateOrderStockReservationParams{
			ID:         resID,
			OrderID:    orderID,
			TargetType: string(domain.StockTargetProductVariant),
			TargetID:   vr.ID,
			Quantity:   int64(qty),
			Status:     string(domain.ReservationStatusReserved),
		}); resErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao registrar reserva de variante", resErr)
		}
	}

	for _, mid := range materialIDs {
		mat := materialMap[mid]
		reqMilli := materialReqs[mid]
		newReservedMilli := mat.ReservedStockMilli + reqMilli
		if _, updErr := q.UpdateMaterialStockBalances(ctx, sqlc.UpdateMaterialStockBalancesParams{
			ID:                 mat.ID,
			CurrentStockMilli:  mat.CurrentStockMilli,
			ReservedStockMilli: newReservedMilli,
		}); updErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao reservar estoque de material", updErr)
		}

		resID, resIDErr := uuid.NewV7()
		if resIDErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao gerar identificador da reserva de material", resIDErr)
		}
		if _, resErr := q.CreateOrderStockReservation(ctx, sqlc.CreateOrderStockReservationParams{
			ID:         resID,
			OrderID:    orderID,
			TargetType: string(domain.StockTargetMaterial),
			TargetID:   mat.ID,
			Quantity:   reqMilli,
			Status:     string(domain.ReservationStatusReserved),
		}); resErr != nil {
			return domain.Order{}, domain.NewInternalError("Erro ao registrar reserva de material", resErr)
		}
	}

	return mapSQLCOrder(orderRow, createdItems, nil)
}

func commitOrderReservationsTx(ctx context.Context, q sqlc.Querier, orderRow sqlc.Order, actorID *uuid.UUID) ([]domain.StockAlert, error) {
	reservations, err := q.ListOrderStockReservationsByOrderIDForUpdate(ctx, orderRow.ID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao bloquear reservas do pedido", err)
	}

	variantIDs, materialIDs := splitReservationTargetIDs(reservations)
	variantMap, materialMap, err := lockReservationTargets(ctx, q, variantIDs, materialIDs)
	if err != nil {
		return nil, err
	}

	// Carrega nome do produto apenas se precisarmos emitir alertas de estoque mínimo.
	productNames := make(map[uuid.UUID]string)
	if len(variantIDs) > 0 {
		productIDs := make([]uuid.UUID, 0, len(variantMap))
		seenProd := make(map[uuid.UUID]struct{}, len(variantMap))
		for _, v := range variantMap {
			if _, seen := seenProd[v.ProductID]; !seen {
				seenProd[v.ProductID] = struct{}{}
				productIDs = append(productIDs, v.ProductID)
			}
		}
		sortUUIDsAsc(productIDs)
		if len(productIDs) > 0 {
			prodRows, pErr := q.ListProductsByIDsForKeyShare(ctx, productIDs)
			if pErr == nil {
				for _, p := range prodRows {
					productNames[p.ID] = p.Name
				}
			}
		}
	}

	alerts := make([]domain.StockAlert, 0)
	for _, res := range reservations {
		if res.Status != string(domain.ReservationStatusReserved) {
			continue
		}

		switch domain.StockTargetType(res.TargetType) {
		case domain.StockTargetProductVariant:
			vr, ok := variantMap[res.TargetID]
			if !ok {
				return nil, domain.NewConflictError("Variante vinculada à reserva não encontrada")
			}
			qty32 := int32(res.Quantity)
			if vr.CurrentStock < qty32 || vr.ReservedStock < qty32 {
				return nil, domain.NewConflictError("Saldo reservado inconsistente na variante para confirmação")
			}
			newCurrent := vr.CurrentStock - qty32
			newReserved := vr.ReservedStock - qty32
			updVar, updErr := q.UpdateProductVariantStockBalances(ctx, sqlc.UpdateProductVariantStockBalancesParams{
				ID:            vr.ID,
				CurrentStock:  newCurrent,
				ReservedStock: newReserved,
			})
			if updErr != nil {
				return nil, domain.NewInternalError("Erro ao baixar estoque da variante na confirmação", updErr)
			}
			variantMap[vr.ID] = updVar

			movID, movIDErr := uuid.NewV7()
			if movIDErr != nil {
				return nil, domain.NewInternalError("Erro ao gerar identificador da movimentação de saída", movIDErr)
			}
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:            movID,
				TargetType:    string(domain.StockTargetProductVariant),
				TargetID:      vr.ID,
				MovementType:  string(domain.MovementOrderOut),
				QuantityDelta: -res.Quantity,
				BalanceAfter:  int64(newCurrent),
				Reason:        fmt.Sprintf("Baixa na confirmação do pedido #%d", orderRow.OrderNumber),
				OrderID:       pgtype.UUID{Bytes: orderRow.ID, Valid: true},
				CreatedBy:     toPGTypeUUID(actorID),
			}); movErr != nil {
				return nil, domain.NewInternalError("Erro ao registrar saída de pedido da variante", movErr)
			}

			newAvail := int64(newCurrent - newReserved)
			if updVar.Active && newAvail <= int64(updVar.MinStock) {
				displayName := updVar.Name
				if pName := productNames[updVar.ProductID]; pName != "" {
					displayName = fmt.Sprintf("%s — %s", pName, updVar.Name)
				}
				alerts = append(alerts, domain.StockAlert{
					TargetType: domain.StockTargetProductVariant,
					TargetID:   updVar.ID,
					Name:       displayName,
					Unit:       string(domain.BaseUnitUnity),
					Available:  maxInt64(newAvail, 0),
					MinStock:   int64(updVar.MinStock),
				})
			}

		case domain.StockTargetMaterial:
			mat, ok := materialMap[res.TargetID]
			if !ok {
				return nil, domain.NewConflictError("Material vinculado à reserva não encontrado")
			}
			if mat.CurrentStockMilli < res.Quantity || mat.ReservedStockMilli < res.Quantity {
				return nil, domain.NewConflictError("Saldo reservado inconsistente no material para confirmação")
			}
			newCurrent := mat.CurrentStockMilli - res.Quantity
			newReserved := mat.ReservedStockMilli - res.Quantity
			updMatRow, updErr := q.UpdateMaterialStockBalances(ctx, sqlc.UpdateMaterialStockBalancesParams{
				ID:                 mat.ID,
				CurrentStockMilli:  newCurrent,
				ReservedStockMilli: newReserved,
			})
			if updErr != nil {
				return nil, domain.NewInternalError("Erro ao baixar estoque de material na confirmação", updErr)
			}
			updMat := mapSQLCMaterial(updMatRow)
			materialMap[mat.ID] = updMat

			costMicro := domain.CalculateMaterialQuantityCostMicroCentsBig(res.Quantity, mat.AvgCostMicroCents)
			totalCostCents, costErr := domain.MicroCentsToCentsRoundHalfUpBig(costMicro)
			if costErr != nil {
				return nil, costErr
			}
			unitCostCents := mat.AvgUnitCostCents()

			movID, movIDErr := uuid.NewV7()
			if movIDErr != nil {
				return nil, domain.NewInternalError("Erro ao gerar identificador da movimentação de material", movIDErr)
			}
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:             movID,
				TargetType:     string(domain.StockTargetMaterial),
				TargetID:       mat.ID,
				MovementType:   string(domain.MovementOrderOut),
				QuantityDelta:  -res.Quantity,
				BalanceAfter:   newCurrent,
				UnitCostCents:  pgtype.Int8{Int64: unitCostCents, Valid: true},
				TotalCostCents: pgtype.Int8{Int64: totalCostCents, Valid: true},
				Reason:         fmt.Sprintf("Baixa na confirmação do pedido #%d", orderRow.OrderNumber),
				OrderID:        pgtype.UUID{Bytes: orderRow.ID, Valid: true},
				CreatedBy:      toPGTypeUUID(actorID),
			}); movErr != nil {
				return nil, domain.NewInternalError("Erro ao registrar saída de pedido do material", movErr)
			}

			if updMat.Active && updMat.IsLowStock() {
				alerts = append(alerts, domain.StockAlert{
					TargetType: domain.StockTargetMaterial,
					TargetID:   updMat.ID,
					Name:       updMat.Name,
					Unit:       string(updMat.BaseUnit),
					Available:  updMat.AvailableStockMilli(),
					MinStock:   updMat.MinStockMilli,
				})
			}
		}

		if _, resUpdErr := q.UpdateOrderStockReservationStatus(ctx, sqlc.UpdateOrderStockReservationStatusParams{
			ID:     res.ID,
			Status: string(domain.ReservationStatusCommitted),
		}); resUpdErr != nil {
			return nil, domain.NewInternalError("Erro ao atualizar status da reserva confirmada", resUpdErr)
		}
	}

	return alerts, nil
}

func releaseOrderReservationsTx(ctx context.Context, q sqlc.Querier, orderID uuid.UUID) error {
	reservations, err := q.ListOrderStockReservationsByOrderIDForUpdate(ctx, orderID)
	if err != nil {
		return domain.NewInternalError("Erro ao bloquear reservas do pedido", err)
	}

	variantIDs, materialIDs := splitReservationTargetIDs(reservations)
	variantMap, materialMap, err := lockReservationTargets(ctx, q, variantIDs, materialIDs)
	if err != nil {
		return err
	}

	for _, res := range reservations {
		if res.Status != string(domain.ReservationStatusReserved) {
			continue
		}

		switch domain.StockTargetType(res.TargetType) {
		case domain.StockTargetProductVariant:
			vr, ok := variantMap[res.TargetID]
			if !ok {
				return domain.NewConflictError("Variante vinculada à reserva não encontrada")
			}
			newReserved := vr.ReservedStock - int32(res.Quantity)
			if newReserved < 0 {
				newReserved = 0
			}
			updVar, updErr := q.UpdateProductVariantStockBalances(ctx, sqlc.UpdateProductVariantStockBalancesParams{
				ID:            vr.ID,
				CurrentStock:  vr.CurrentStock,
				ReservedStock: newReserved,
			})
			if updErr != nil {
				return domain.NewInternalError("Erro ao liberar reserva da variante", updErr)
			}
			variantMap[vr.ID] = updVar

		case domain.StockTargetMaterial:
			mat, ok := materialMap[res.TargetID]
			if !ok {
				return domain.NewConflictError("Material vinculado à reserva não encontrado")
			}
			newReserved := mat.ReservedStockMilli - res.Quantity
			if newReserved < 0 {
				newReserved = 0
			}
			updMatRow, updErr := q.UpdateMaterialStockBalances(ctx, sqlc.UpdateMaterialStockBalancesParams{
				ID:                 mat.ID,
				CurrentStockMilli:  mat.CurrentStockMilli,
				ReservedStockMilli: newReserved,
			})
			if updErr != nil {
				return domain.NewInternalError("Erro ao liberar reserva do material", updErr)
			}
			materialMap[mat.ID] = mapSQLCMaterial(updMatRow)
		}

		if _, resUpdErr := q.UpdateOrderStockReservationStatus(ctx, sqlc.UpdateOrderStockReservationStatusParams{
			ID:     res.ID,
			Status: string(domain.ReservationStatusReleased),
		}); resUpdErr != nil {
			return domain.NewInternalError("Erro ao marcar reserva como liberada", resUpdErr)
		}
	}

	return nil
}

func handleConfirmedOrderCancellationStockTx(
	ctx context.Context,
	q sqlc.Querier,
	orderRow sqlc.Order,
	action domain.CancelStockAction,
	actorID *uuid.UUID,
) error {
	reservations, err := q.ListOrderStockReservationsByOrderIDForUpdate(ctx, orderRow.ID)
	if err != nil {
		return domain.NewInternalError("Erro ao bloquear reservas do pedido cancelado", err)
	}

	variantIDs, materialIDs := splitReservationTargetIDs(reservations)
	variantMap, materialMap, err := lockReservationTargets(ctx, q, variantIDs, materialIDs)
	if err != nil {
		return err
	}

	for _, res := range reservations {
		if res.Status != string(domain.ReservationStatusCommitted) {
			continue
		}

		switch domain.StockTargetType(res.TargetType) {
		case domain.StockTargetProductVariant:
			vr, ok := variantMap[res.TargetID]
			if !ok {
				return domain.NewConflictError("Variante vinculada ao pedido não encontrada")
			}
			qty32 := int32(res.Quantity)
			restockedBalance := int64(vr.CurrentStock) + res.Quantity

			if action == domain.CancelStockActionRestock {
				updVar, updErr := q.UpdateProductVariantStockBalances(ctx, sqlc.UpdateProductVariantStockBalancesParams{
					ID:            vr.ID,
					CurrentStock:  vr.CurrentStock + qty32,
					ReservedStock: vr.ReservedStock,
				})
				if updErr != nil {
					return domain.NewInternalError("Erro ao estornar estoque da variante", updErr)
				}
				variantMap[vr.ID] = updVar
			}

			refundMovID, errID := uuid.NewV7()
			if errID != nil {
				return domain.NewInternalError("Erro ao gerar identificador do estorno", errID)
			}
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:            refundMovID,
				TargetType:    string(domain.StockTargetProductVariant),
				TargetID:      vr.ID,
				MovementType:  string(domain.MovementCancellationRefund),
				QuantityDelta: res.Quantity,
				BalanceAfter:  restockedBalance,
				Reason:        fmt.Sprintf("Estorno por cancelamento do pedido #%d", orderRow.OrderNumber),
				OrderID:       pgtype.UUID{Bytes: orderRow.ID, Valid: true},
				CreatedBy:     toPGTypeUUID(actorID),
			}); movErr != nil {
				return domain.NewInternalError("Erro ao registrar estorno de cancelamento da variante", movErr)
			}

			if action == domain.CancelStockActionLoss {
				lossMovID, errLossID := uuid.NewV7()
				if errLossID != nil {
					return domain.NewInternalError("Erro ao gerar identificador da perda", errLossID)
				}
				if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
					ID:            lossMovID,
					TargetType:    string(domain.StockTargetProductVariant),
					TargetID:      vr.ID,
					MovementType:  string(domain.MovementLoss),
					QuantityDelta: -res.Quantity,
					BalanceAfter:  int64(vr.CurrentStock),
					Reason:        fmt.Sprintf("Descarte no cancelamento do pedido #%d", orderRow.OrderNumber),
					OrderID:       pgtype.UUID{Bytes: orderRow.ID, Valid: true},
					CreatedBy:     toPGTypeUUID(actorID),
				}); movErr != nil {
					return domain.NewInternalError("Erro ao registrar perda no cancelamento da variante", movErr)
				}
			}

		case domain.StockTargetMaterial:
			mat, ok := materialMap[res.TargetID]
			if !ok {
				return domain.NewConflictError("Material vinculado ao pedido não encontrado")
			}
			restockedBalance := mat.CurrentStockMilli + res.Quantity

			costMicro := domain.CalculateMaterialQuantityCostMicroCentsBig(res.Quantity, mat.AvgCostMicroCents)
			totalCostCents, costErr := domain.MicroCentsToCentsRoundHalfUpBig(costMicro)
			if costErr != nil {
				return costErr
			}
			unitCostCents := mat.AvgUnitCostCents()

			if action == domain.CancelStockActionRestock {
				updMatRow, updErr := q.UpdateMaterialStockBalances(ctx, sqlc.UpdateMaterialStockBalancesParams{
					ID:                 mat.ID,
					CurrentStockMilli:  restockedBalance,
					ReservedStockMilli: mat.ReservedStockMilli,
				})
				if updErr != nil {
					return domain.NewInternalError("Erro ao estornar estoque de material", updErr)
				}
				materialMap[mat.ID] = mapSQLCMaterial(updMatRow)
			}

			refundMovID, errID := uuid.NewV7()
			if errID != nil {
				return domain.NewInternalError("Erro ao gerar identificador do estorno de material", errID)
			}
			if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
				ID:             refundMovID,
				TargetType:     string(domain.StockTargetMaterial),
				TargetID:       mat.ID,
				MovementType:   string(domain.MovementCancellationRefund),
				QuantityDelta:  res.Quantity,
				BalanceAfter:   restockedBalance,
				UnitCostCents:  pgtype.Int8{Int64: unitCostCents, Valid: true},
				TotalCostCents: pgtype.Int8{Int64: totalCostCents, Valid: true},
				Reason:         fmt.Sprintf("Estorno por cancelamento do pedido #%d", orderRow.OrderNumber),
				OrderID:        pgtype.UUID{Bytes: orderRow.ID, Valid: true},
				CreatedBy:      toPGTypeUUID(actorID),
			}); movErr != nil {
				return domain.NewInternalError("Erro ao registrar estorno de cancelamento do material", movErr)
			}

			if action == domain.CancelStockActionLoss {
				lossMovID, errLossID := uuid.NewV7()
				if errLossID != nil {
					return domain.NewInternalError("Erro ao gerar identificador da perda de material", errLossID)
				}
				if _, movErr := q.CreateStockMovement(ctx, sqlc.CreateStockMovementParams{
					ID:             lossMovID,
					TargetType:     string(domain.StockTargetMaterial),
					TargetID:       mat.ID,
					MovementType:   string(domain.MovementLoss),
					QuantityDelta:  -res.Quantity,
					BalanceAfter:   mat.CurrentStockMilli,
					UnitCostCents:  pgtype.Int8{Int64: unitCostCents, Valid: true},
					TotalCostCents: pgtype.Int8{Int64: totalCostCents, Valid: true},
					Reason:         fmt.Sprintf("Descarte no cancelamento do pedido #%d", orderRow.OrderNumber),
					OrderID:        pgtype.UUID{Bytes: orderRow.ID, Valid: true},
					CreatedBy:      toPGTypeUUID(actorID),
				}); movErr != nil {
					return domain.NewInternalError("Erro ao registrar perda no cancelamento do material", movErr)
				}
			}
		}

		nextResStatus := domain.ReservationStatusRestocked
		if action == domain.CancelStockActionLoss {
			nextResStatus = domain.ReservationStatusLoss
		}
		if _, resUpdErr := q.UpdateOrderStockReservationStatus(ctx, sqlc.UpdateOrderStockReservationStatusParams{
			ID:     res.ID,
			Status: string(nextResStatus),
		}); resUpdErr != nil {
			return domain.NewInternalError("Erro ao atualizar status da reserva cancelada", resUpdErr)
		}
	}

	return nil
}

func splitReservationTargetIDs(reservations []sqlc.OrderStockReservation) (variantIDs, materialIDs []uuid.UUID) {
	seenVar := make(map[uuid.UUID]struct{})
	seenMat := make(map[uuid.UUID]struct{})
	for _, r := range reservations {
		switch domain.StockTargetType(r.TargetType) {
		case domain.StockTargetProductVariant:
			if _, ok := seenVar[r.TargetID]; !ok {
				seenVar[r.TargetID] = struct{}{}
				variantIDs = append(variantIDs, r.TargetID)
			}
		case domain.StockTargetMaterial:
			if _, ok := seenMat[r.TargetID]; !ok {
				seenMat[r.TargetID] = struct{}{}
				materialIDs = append(materialIDs, r.TargetID)
			}
		}
	}
	sortUUIDsAsc(variantIDs)
	sortUUIDsAsc(materialIDs)
	return variantIDs, materialIDs
}

func lockReservationTargets(
	ctx context.Context,
	q sqlc.Querier,
	variantIDs, materialIDs []uuid.UUID,
) (map[uuid.UUID]sqlc.ProductVariant, map[uuid.UUID]domain.Material, error) {
	variantMap := make(map[uuid.UUID]sqlc.ProductVariant, len(variantIDs))
	if len(variantIDs) > 0 {
		rows, err := q.ListProductVariantsByIDsForUpdate(ctx, variantIDs)
		if err != nil {
			return nil, nil, domain.NewInternalError("Erro ao bloquear variações da reserva", err)
		}
		for _, r := range rows {
			variantMap[r.ID] = r
		}
	}

	materialMap := make(map[uuid.UUID]domain.Material, len(materialIDs))
	if len(materialIDs) > 0 {
		rows, err := q.ListMaterialsByIDsForUpdate(ctx, materialIDs)
		if err != nil {
			return nil, nil, domain.NewInternalError("Erro ao bloquear materiais da reserva", err)
		}
		for _, r := range rows {
			materialMap[r.ID] = mapSQLCMaterial(r)
		}
	}

	return variantMap, materialMap, nil
}

func (s *OrderService) publishOrderCreated(ctx context.Context, order domain.Order) {
	s.publisher.PublishOrderCreated(ctx, OrderCreatedEvent{
		OrderID:       order.ID,
		OrderNumber:   order.OrderNumber,
		Origin:        order.Origin,
		Type:          order.Type,
		Status:        order.Status,
		PaymentMethod: order.PaymentMethod,
		PaymentStatus: order.PaymentStatus,
		TotalCents:    order.TotalCents,
		CustomerName:  order.CustomerName,
		ItemsCount:    len(order.Items),
		ScheduledFor:  order.ScheduledFor,
		CreatedAt:     order.CreatedAt,
	})
}

func validateOrderCommonInput(
	orderType domain.OrderType,
	customerName string,
	customerPhone string,
	requirePhone bool,
	customerEmail string,
	addr *domain.DeliveryAddress,
	paymentMethod domain.PaymentMethod,
	changeForCents *int64,
	items []OrderItemInput,
) (*domain.DeliveryAddress, error) {
	details := make(map[string]any)

	if !orderType.IsValid() {
		details["type"] = "deve ser entrega ou retirada"
	}
	if utf8.RuneCountInString(strings.TrimSpace(customerName)) < 2 {
		details["customer_name"] = "deve ter pelo menos 2 caracteres"
	}
	trimmedPhone := strings.TrimSpace(customerPhone)
	if requirePhone && utf8.RuneCountInString(trimmedPhone) < 8 {
		details["customer_phone"] = "telefone deve ter pelo menos 8 caracteres"
	}
	trimmedEmail := strings.TrimSpace(customerEmail)
	if trimmedEmail != "" && !isValidOptionalEmail(trimmedEmail) {
		details["customer_email"] = "formato de e-mail inválido"
	}

	var normalizedAddr *domain.DeliveryAddress
	if orderType == domain.OrderTypeDelivery {
		if addr == nil {
			details["delivery_address"] = "endereço de entrega é obrigatório para pedidos do tipo entrega"
		} else {
			norm := domain.DeliveryAddress{
				Street:       strings.TrimSpace(addr.Street),
				Number:       strings.TrimSpace(addr.Number),
				Complement:   strings.TrimSpace(addr.Complement),
				Neighborhood: strings.TrimSpace(addr.Neighborhood),
				City:         strings.TrimSpace(addr.City),
				State:        strings.ToUpper(strings.TrimSpace(addr.State)),
				ZipCode:      strings.TrimSpace(addr.ZipCode),
				Reference:    strings.TrimSpace(addr.Reference),
			}
			if utf8.RuneCountInString(norm.Street) < 2 {
				details["delivery_address.street"] = "rua é obrigatória"
			}
			if norm.Number == "" {
				details["delivery_address.number"] = "número é obrigatório"
			}
			if utf8.RuneCountInString(norm.Neighborhood) < 2 {
				details["delivery_address.neighborhood"] = "bairro é obrigatório"
			}
			if utf8.RuneCountInString(norm.City) < 2 {
				details["delivery_address.city"] = "cidade é obrigatória"
			}
			if len(norm.State) != 2 {
				details["delivery_address.state"] = "UF deve ter 2 letras"
			}
			if len(norm.ZipCode) < 8 || len(norm.ZipCode) > 9 {
				details["delivery_address.zip_code"] = "CEP inválido"
			}
			normalizedAddr = &norm
		}
	}

	if !paymentMethod.IsValid() {
		details["payment_method"] = "forma de pagamento inválida"
	}
	if changeForCents != nil && *changeForCents < 0 {
		details["change_for_cents"] = "troco não pode ser negativo"
	}

	if len(items) == 0 {
		details["items"] = "informe ao menos um item no pedido"
	}
	for i, it := range items {
		if it.ProductVariantID == uuid.Nil {
			details[fmt.Sprintf("items[%d].product_variant_id", i)] = "variante inválida"
		}
		if it.Quantity <= 0 || it.Quantity > math.MaxInt32 {
			details[fmt.Sprintf("items[%d].quantity", i)] = "quantidade deve ser positiva"
		}
	}

	if len(details) > 0 {
		return nil, domain.NewValidationError("Dados inválidos para criação do pedido", details)
	}

	// Valida compatibilidade entre tipo de pedido e pagamento (troco vs total será revalidado após apurar o total).
	if err := domain.ValidateOrderPaymentMethod(orderType, paymentMethod, changeForCents, 0); err != nil {
		return nil, err
	}

	return normalizedAddr, nil
}

func hashPublicOrderRequest(input CreatePublicOrderInput, normalizedAddr *domain.DeliveryAddress) (string, error) {
	type hashItem struct {
		VariantID uuid.UUID `json:"product_variant_id"`
		Quantity  int       `json:"quantity"`
		Notes     string    `json:"notes"`
	}
	type hashPayload struct {
		Type            domain.OrderType        `json:"type"`
		CustomerName    string                  `json:"customer_name"`
		CustomerPhone   string                  `json:"customer_phone"`
		CustomerEmail   string                  `json:"customer_email"`
		DeliveryAddress *domain.DeliveryAddress `json:"delivery_address,omitempty"`
		PaymentMethod   domain.PaymentMethod    `json:"payment_method"`
		ChangeForCents  *int64                  `json:"change_for_cents,omitempty"`
		Notes           string                  `json:"notes"`
		ScheduledFor    string                  `json:"scheduled_for,omitempty"`
		Items           []hashItem              `json:"items"`
	}

	items := make([]hashItem, 0, len(input.Items))
	for _, it := range input.Items {
		items = append(items, hashItem{
			VariantID: it.ProductVariantID,
			Quantity:  it.Quantity,
			Notes:     strings.TrimSpace(it.Notes),
		})
	}
	var sched string
	if input.ScheduledFor != nil {
		sched = input.ScheduledFor.UTC().Format(time.RFC3339Nano)
	}

	payload := hashPayload{
		Type:            input.Type,
		CustomerName:    strings.TrimSpace(input.CustomerName),
		CustomerPhone:   strings.TrimSpace(input.CustomerPhone),
		CustomerEmail:   strings.TrimSpace(input.CustomerEmail),
		DeliveryAddress: normalizedAddr,
		PaymentMethod:   input.PaymentMethod,
		ChangeForCents:  input.ChangeForCents,
		Notes:           strings.TrimSpace(input.Notes),
		ScheduledFor:    sched,
		Items:           items,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func isPaymentMethodAccepted(accepted []domain.PaymentMethod, method domain.PaymentMethod) bool {
	for _, m := range accepted {
		if m == method {
			return true
		}
	}
	return false
}

func sortUUIDsAsc(ids []uuid.UUID) {
	sort.Slice(ids, func(i, j int) bool {
		return bytes.Compare(ids[i][:], ids[j][:]) < 0
	})
}

func toPGTypeUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func toPGTypeInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func toPGTypeTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func pgTimestamptzToPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func pgInt8ToPtr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func pgUUIDToPtr(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	val := uuid.UUID(v.Bytes)
	return &val
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func mapSQLCOrder(row sqlc.Order, itemRows []sqlc.OrderItem, alerts []domain.StockAlert) (domain.Order, error) {
	var addr *domain.DeliveryAddress
	if len(row.DeliveryAddress) > 0 && string(row.DeliveryAddress) != "null" {
		var parsed domain.DeliveryAddress
		if err := json.Unmarshal(row.DeliveryAddress, &parsed); err != nil {
			return domain.Order{}, err
		}
		addr = &parsed
	}

	items := make([]domain.OrderItem, 0, len(itemRows))
	for _, it := range itemRows {
		items = append(items, domain.OrderItem{
			ID:                    it.ID,
			OrderID:               it.OrderID,
			ProductID:             it.ProductID,
			ProductVariantID:      it.ProductVariantID,
			ProductNameSnapshot:   it.ProductNameSnapshot,
			VariantNameSnapshot:   it.VariantNameSnapshot,
			ServiceTypeSnapshot:   domain.ServiceType(it.ServiceTypeSnapshot),
			PriceSnapshotCents:    it.PriceSnapshotCents,
			UnitCostSnapshotCents: it.UnitCostSnapshotCents,
			Quantity:              int(it.Quantity),
			Notes:                 it.Notes,
			CreatedAt:             it.CreatedAt.UTC(),
		})
	}

	if alerts == nil {
		alerts = []domain.StockAlert{}
	}

	return domain.Order{
		ID:                   row.ID,
		OrderNumber:          row.OrderNumber,
		PublicToken:          row.PublicToken,
		CustomerID:           pgUUIDToPtr(row.CustomerID),
		CustomerName:         row.CustomerName,
		CustomerPhone:        row.CustomerPhone,
		CustomerEmail:        row.CustomerEmail,
		DeliveryAddress:      addr,
		Origin:               domain.OrderOrigin(row.Origin),
		Type:                 domain.OrderType(row.OrderType),
		Status:               domain.OrderStatus(row.Status),
		SubtotalCents:        row.SubtotalCents,
		DeliveryFeeCents:     row.DeliveryFeeCents,
		DiscountCents:        row.DiscountCents,
		TotalCents:           row.TotalCents,
		ChangeForCents:       pgInt8ToPtr(row.ChangeForCents),
		PaymentMethod:        domain.PaymentMethod(row.PaymentMethod),
		PaymentStatus:        domain.PaymentStatus(row.PaymentStatus),
		Notes:                row.Notes,
		CancellationReason:   row.CancellationReason,
		ScheduledFor:         pgTimestamptzToPtr(row.ScheduledFor),
		ReservationExpiresAt: pgTimestamptzToPtr(row.ReservationExpiresAt),
		CreatedBy:            pgUUIDToPtr(row.CreatedBy),
		ConfirmedAt:          pgTimestamptzToPtr(row.ConfirmedAt),
		CancelledAt:          pgTimestamptzToPtr(row.CancelledAt),
		Items:                items,
		LowStockAlerts:       alerts,
		CreatedAt:            row.CreatedAt.UTC(),
		UpdatedAt:            row.UpdatedAt.UTC(),
	}, nil
}
