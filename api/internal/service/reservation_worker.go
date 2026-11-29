package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

const (
	defaultReservationWorkerInterval  = 30 * time.Second
	defaultReservationWorkerBatchSize = 50
	defaultExpiredPixCancelReason     = "Reserva Pix expirada automaticamente"
)

// ReservationWorkerConfig configura o ciclo de varredura do worker de expiração de reservas Pix.
type ReservationWorkerConfig struct {
	Interval  time.Duration
	BatchSize int
}

// ReservationWorker cancela periodicamente pedidos Pix online com reserva vencida e libera o estoque.
type ReservationWorker struct {
	runInTx   orderTxRunner
	publisher OrderEventPublisher
	interval  time.Duration
	batchSize int
	log       *slog.Logger
	nowFunc   func() time.Time
}

// NewReservationWorker constrói o worker periódico de expiração de reservas Pix.
func NewReservationWorker(
	pool *pgxpool.Pool,
	publisher OrderEventPublisher,
	cfg ReservationWorkerConfig,
	log *slog.Logger,
) (*ReservationWorker, error) {
	if pool == nil {
		return nil, errors.New("reservation worker requires database pool")
	}
	return newReservationWorkerWithRunner(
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

func newReservationWorkerWithRunner(
	runInTx orderTxRunner,
	publisher OrderEventPublisher,
	cfg ReservationWorkerConfig,
	log *slog.Logger,
) *ReservationWorker {
	if publisher == nil {
		publisher = noopOrderEventPublisher{}
	}
	if log == nil {
		log = slog.Default()
	}
	interval := cfg.Interval
	if interval <= 0 {
		interval = defaultReservationWorkerInterval
	}
	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = defaultReservationWorkerBatchSize
	}

	return &ReservationWorker{
		runInTx:   runInTx,
		publisher: publisher,
		interval:  interval,
		batchSize: batchSize,
		log:       log,
		nowFunc:   time.Now,
	}
}

// Run executa a varredura periódica de reservas expiradas até o cancelamento do contexto.
func (w *ReservationWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			expiredCount, err := w.ProcessExpiredOnce(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return
				}
				w.log.Error("failed to expire pix order reservations", slog.String("error", err.Error()))
				continue
			}
			if expiredCount > 0 {
				w.log.Info("expired pix order reservations", slog.Int("count", expiredCount))
			}
		}
	}
}

// ProcessExpiredOnce processa em uma transação até BatchSize pedidos Pix vencidos usando FOR UPDATE SKIP LOCKED.
func (w *ReservationWorker) ProcessExpiredOnce(ctx context.Context) (int, error) {
	now := w.nowFunc().UTC()
	var events []OrderExpiredEvent

	txErr := w.runInTx(ctx, func(q sqlc.Querier) error {
		expiredRows, err := q.ListExpiredPixOrdersForUpdateSkipLocked(ctx, sqlc.ListExpiredPixOrdersForUpdateSkipLockedParams{
			NowAt: now,
			Limit: int32(w.batchSize),
		})
		if err != nil {
			return domain.NewInternalError("Erro ao buscar reservas Pix expiradas", err)
		}
		if len(expiredRows) == 0 {
			return nil
		}

		events = make([]OrderExpiredEvent, 0, len(expiredRows))
		for _, orderRow := range expiredRows {
			if relErr := releaseOrderReservationsTx(ctx, q, orderRow.ID); relErr != nil {
				return relErr
			}

			if expPayErr := q.ExpirePendingPaymentsByOrderID(ctx, orderRow.ID); expPayErr != nil {
				return domain.NewInternalError("Erro ao expirar pagamentos Pix pendentes", expPayErr)
			}

			if orderRow.OrderType == string(domain.OrderTypeDelivery) {
				delRow, delErr := q.GetDeliveryByOrderIDForUpdate(ctx, orderRow.ID)
				if delErr != nil && !errors.Is(delErr, pgx.ErrNoRows) {
					return domain.NewInternalError("Erro ao consultar entrega do pedido Pix expirado", delErr)
				}
				if delErr == nil &&
					delRow.Status != string(domain.DeliveryStatusDelivered) &&
					delRow.Status != string(domain.DeliveryStatusFailed) {
					if _, updDelErr := q.UpdateDeliveryStatus(ctx, sqlc.UpdateDeliveryStatusParams{
						ID:            delRow.ID,
						Status:        string(domain.DeliveryStatusFailed),
						FailureReason: defaultExpiredPixCancelReason,
						DispatchedAt:  delRow.DispatchedAt,
						DeliveredAt:   delRow.DeliveredAt,
					}); updDelErr != nil {
						return domain.NewInternalError("Erro ao marcar entrega como falhou na expiração do Pix", updDelErr)
					}
				}
			}

			updatedRow, updErr := q.UpdateOrderState(ctx, sqlc.UpdateOrderStateParams{
				ID:                   orderRow.ID,
				Status:               string(domain.OrderStatusCancelled),
				PaymentStatus:        string(domain.PaymentStatusExpired),
				ReservationExpiresAt: pgtype.Timestamptz{},
				ConfirmedAt:          orderRow.ConfirmedAt,
				CancelledAt:          pgtype.Timestamptz{Time: now, Valid: true},
				CancellationReason:   defaultExpiredPixCancelReason,
			})
			if updErr != nil {
				return domain.NewInternalError("Erro ao cancelar pedido Pix expirado", updErr)
			}

			events = append(events, OrderExpiredEvent{
				OrderID:       updatedRow.ID,
				OrderNumber:   updatedRow.OrderNumber,
				Status:        domain.OrderStatus(updatedRow.Status),
				PaymentStatus: domain.PaymentStatus(updatedRow.PaymentStatus),
				ExpiredAt:     now,
			})
		}

		return nil
	})
	if txErr != nil {
		return 0, txErr
	}

	for _, ev := range events {
		w.publisher.PublishOrderExpired(ctx, ev)
	}

	return len(events), nil
}
