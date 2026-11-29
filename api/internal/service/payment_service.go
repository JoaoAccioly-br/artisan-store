package service

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

// PaymentService gerencia consulta de pagamentos e processamento autenticado/idempotente de webhooks Pix.
type PaymentService struct {
	queries   sqlc.Querier
	runInTx   orderTxRunner
	provider  payment.Provider
	publisher OrderEventPublisher
	log       *slog.Logger
	nowFunc   func() time.Time
}

// NewPaymentService constrói uma instância de PaymentService validando suas dependências.
func NewPaymentService(
	pool *pgxpool.Pool,
	provider payment.Provider,
	publisher OrderEventPublisher,
	log *slog.Logger,
) (*PaymentService, error) {
	if pool == nil {
		return nil, errors.New("payment service requires database pool")
	}
	if provider == nil {
		return nil, errors.New("payment service requires payment provider")
	}
	return newPaymentServiceWithQuerier(
		sqlc.New(pool),
		func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return repository.WithTx(ctx, pool, func(q *sqlc.Queries) error {
				return fn(q)
			})
		},
		provider,
		publisher,
		log,
	), nil
}

func newPaymentServiceWithQuerier(
	queries sqlc.Querier,
	runInTx orderTxRunner,
	provider payment.Provider,
	publisher OrderEventPublisher,
	log *slog.Logger,
) *PaymentService {
	if publisher == nil {
		publisher = noopOrderEventPublisher{}
	}
	if log == nil {
		log = slog.Default()
	}
	return &PaymentService{
		queries:   queries,
		runInTx:   runInTx,
		provider:  provider,
		publisher: publisher,
		log:       log,
		nowFunc:   time.Now,
	}
}

// ListOrderPayments retorna todos os registros de pagamento vinculados a um pedido.
func (s *PaymentService) ListOrderPayments(ctx context.Context, orderID uuid.UUID) ([]domain.Payment, error) {
	if _, err := s.queries.GetOrderByID(ctx, orderID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Pedido não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar pedido", err)
	}

	rows, err := s.queries.ListPaymentsByOrderID(ctx, orderID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao listar pagamentos do pedido", err)
	}

	out := make([]domain.Payment, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLCPayment(r))
	}
	return out, nil
}

// HandlePixWebhook valida a assinatura HMAC-SHA256 sobre os bytes brutos, garante idempotência,
// valida o valor, confirma pedidos pendentes com baixa de estoque e trata pagamentos tardios com segurança.
func (s *PaymentService) HandlePixWebhook(ctx context.Context, headers http.Header, rawBody []byte) (string, error) {
	if err := s.provider.VerifyWebhook(headers, rawBody); err != nil {
		return "", err
	}

	ev, err := s.provider.ParseWebhook(rawBody)
	if err != nil {
		return "", err
	}

	if ev.Status != "paid" {
		s.log.Info("ignoring non-paid pix webhook event",
			slog.String("txid", ev.TxID),
			slog.String("status", ev.Status),
		)
		return "ignored", nil
	}

	now := s.nowFunc().UTC()
	var (
		resultStatus     string
		confirmedOrder   *OrderUpdatedEvent
		lowStockAlerts   []domain.StockAlert
		confirmedOrderID uuid.UUID
		lateRefundReq    *payment.RefundRequest
		latePaymentID    uuid.UUID
	)

	// Leitura prévia sem lock para respeitar a ordem canônica de locks: orders -> payments.
	payLookup, lookupErr := s.queries.GetPaymentByTxID(ctx, pgtype.Text{String: ev.TxID, Valid: true})
	if lookupErr != nil {
		if errors.Is(lookupErr, pgx.ErrNoRows) {
			return "", domain.NewNotFoundError("Pagamento não encontrado para o txid informado")
		}
		return "", domain.NewInternalError("Erro ao consultar pagamento pelo txid", lookupErr)
	}

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		orderRow, err := q.GetOrderByIDForUpdate(ctx, payLookup.OrderID)
		if err != nil {
			return domain.NewInternalError("Erro ao bloquear pedido vinculado ao pagamento", err)
		}

		payRow, err := q.GetPaymentByTxIDForUpdate(ctx, pgtype.Text{String: ev.TxID, Valid: true})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Pagamento não encontrado para o txid informado")
			}
			return domain.NewInternalError("Erro ao bloquear pagamento pelo txid", err)
		}

		if payRow.Status == string(domain.PaymentRecordStatusPaid) {
			resultStatus = "already_paid"
			return nil
		}

		if ev.AmountCents != payRow.AmountCents {
			s.log.Warn("pix webhook amount mismatch",
				slog.String("txid", ev.TxID),
				slog.String("order_id", orderRow.ID.String()),
				slog.Int64("expected_cents", payRow.AmountCents),
				slog.Int64("received_cents", ev.AmountCents),
			)
			return domain.NewValidationError("Valor do pagamento no webhook diverge da cobrança registrada", map[string]any{
				"expected_cents": payRow.AmountCents,
				"received_cents": ev.AmountCents,
			})
		}

		// Pagamento tardio após expiração ou cancelamento: nunca revive o pedido nem altera estoque.
		if payRow.Status == string(domain.PaymentRecordStatusExpired) ||
			payRow.Status == string(domain.PaymentRecordStatusRefunded) ||
			orderRow.Status == string(domain.OrderStatusCancelled) {
			s.log.Warn("late pix webhook received for expired or cancelled order",
				slog.String("txid", ev.TxID),
				slog.String("order_id", orderRow.ID.String()),
				slog.String("payment_status", payRow.Status),
				slog.String("order_status", orderRow.Status),
			)
			if payRow.Status != string(domain.PaymentRecordStatusRefunded) &&
				payRow.Provider != domain.PaymentProviderNameManual {
				latePaymentID = payRow.ID
				lateRefundReq = &payment.RefundRequest{
					TxID:        ev.TxID,
					ExternalRef: payRow.ExternalRef.String,
					AmountCents: payRow.AmountCents,
					Reason:      "Pagamento Pix recebido após expiração ou cancelamento do pedido",
				}
			}
			resultStatus = "late_payment_rejected"
			return nil
		}

		if orderRow.Status != string(domain.OrderStatusNew) {
			return domain.NewOrderInvalidTransitionError(
				domain.OrderStatus(orderRow.Status),
				domain.OrderStatusConfirmed,
				domain.OrderType(orderRow.OrderType),
			)
		}

		paidAt := now
		if ev.PaidAt != nil {
			paidAt = ev.PaidAt.UTC()
		}

		if _, err := q.MarkPaymentPaid(ctx, sqlc.MarkPaymentPaidParams{
			ID:          payRow.ID,
			PaidAt:      pgtype.Timestamptz{Time: paidAt, Valid: true},
			ExternalRef: ev.ExternalRef,
		}); err != nil {
			return domain.NewInternalError("Erro ao marcar pagamento como pago", err)
		}

		alerts, commitErr := commitOrderReservationsTx(ctx, q, orderRow, nil)
		if commitErr != nil {
			return commitErr
		}
		lowStockAlerts = alerts

		savedOrder, updErr := q.UpdateOrderState(ctx, sqlc.UpdateOrderStateParams{
			ID:                   orderRow.ID,
			Status:               string(domain.OrderStatusConfirmed),
			PaymentStatus:        string(domain.PaymentStatusPaid),
			ReservationExpiresAt: pgtype.Timestamptz{},
			ConfirmedAt:          pgtype.Timestamptz{Time: now, Valid: true},
			CancelledAt:          orderRow.CancelledAt,
			CancellationReason:   orderRow.CancellationReason,
		})
		if updErr != nil {
			return domain.NewInternalError("Erro ao confirmar pedido após pagamento Pix", updErr)
		}

		confirmedOrderID = savedOrder.ID
		confirmedOrder = &OrderUpdatedEvent{
			OrderID:        savedOrder.ID,
			OrderNumber:    savedOrder.OrderNumber,
			PreviousStatus: domain.OrderStatus(orderRow.Status),
			Status:         domain.OrderStatus(savedOrder.Status),
			PaymentStatus:  domain.PaymentStatus(savedOrder.PaymentStatus),
			UpdatedAt:      savedOrder.UpdatedAt.UTC(),
		}
		resultStatus = "confirmed"
		return nil
	})
	if txErr != nil {
		return "", txErr
	}

	if lateRefundReq != nil {
		if refErr := s.provider.RefundPixCharge(ctx, *lateRefundReq); refErr != nil {
			s.log.Error("failed to refund late pix payment",
				slog.String("payment_id", latePaymentID.String()),
				slog.String("txid", lateRefundReq.TxID),
				slog.String("error", refErr.Error()),
			)
		} else if markErr := s.runInTx(ctx, func(q sqlc.Querier) error {
			_, err := q.MarkPaymentRefunded(ctx, sqlc.MarkPaymentRefundedParams{
				ID:         latePaymentID,
				RefundedAt: pgtype.Timestamptz{Time: s.nowFunc().UTC(), Valid: true},
			})
			return err
		}); markErr != nil {
			s.log.Error("failed to persist late pix refund state",
				slog.String("payment_id", latePaymentID.String()),
				slog.String("error", markErr.Error()),
			)
		}
	}

	if confirmedOrder != nil {
		s.publisher.PublishOrderUpdated(ctx, *confirmedOrder)
	}
	if len(lowStockAlerts) > 0 {
		idCopy := confirmedOrderID
		s.publisher.PublishStockLow(ctx, StockLowEvent{
			OrderID: &idCopy,
			Alerts:  lowStockAlerts,
		})
	}

	return resultStatus, nil
}

func mapSQLCPayment(row sqlc.Payment) domain.Payment {
	return domain.Payment{
		ID:            row.ID,
		OrderID:       row.OrderID,
		Provider:      row.Provider,
		Method:        domain.PaymentMethod(row.Method),
		Status:        domain.PaymentRecordStatus(row.Status),
		AmountCents:   row.AmountCents,
		TxID:          row.Txid.String,
		ExternalRef:   row.ExternalRef.String,
		QRCodePayload: row.QrCodePayload,
		ExpiresAt:     pgTimestamptzToPtr(row.ExpiresAt),
		PaidAt:        pgTimestamptzToPtr(row.PaidAt),
		RefundedAt:    pgTimestamptzToPtr(row.RefundedAt),
		CreatedAt:     row.CreatedAt.UTC(),
		UpdatedAt:     row.UpdatedAt.UTC(),
	}
}
