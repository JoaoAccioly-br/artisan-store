package service

import (
	"bytes"
	"context"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type recordedOrderEvents struct {
	mu      sync.Mutex
	created []OrderCreatedEvent
	updated []OrderUpdatedEvent
	expired []OrderExpiredEvent
	stock   []StockLowEvent
}

func (r *recordedOrderEvents) PublishOrderCreated(_ context.Context, ev OrderCreatedEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.created = append(r.created, ev)
}

func (r *recordedOrderEvents) PublishOrderUpdated(_ context.Context, ev OrderUpdatedEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updated = append(r.updated, ev)
}

func (r *recordedOrderEvents) PublishOrderExpired(_ context.Context, ev OrderExpiredEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.expired = append(r.expired, ev)
}

func (r *recordedOrderEvents) PublishStockLow(_ context.Context, ev StockLowEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stock = append(r.stock, ev)
}

// fakeOrderDB simula armazenamento em memória compatível com sqlc.Querier e rollback transacional.
type fakeOrderDB struct {
	sqlc.Querier // embedding para métodos não utilizados em pedidos
	mu           sync.Mutex
	state        fakeOrderState
	raceKeyOnce  map[string]bool
	failTxCommit error
}

type fakeOrderState struct {
	settings        sqlc.StoreSetting
	products        map[uuid.UUID]sqlc.Product
	variants        map[uuid.UUID]sqlc.ProductVariant
	recipes         map[uuid.UUID]sqlc.Recipe
	recipeItems     map[uuid.UUID][]sqlc.RecipeItem
	materials       map[uuid.UUID]sqlc.Material
	orders          map[uuid.UUID]sqlc.Order
	orderItems      map[uuid.UUID][]sqlc.OrderItem
	reservations    map[uuid.UUID]sqlc.OrderStockReservation
	idempotencyKeys map[string]sqlc.OrderIdempotencyKey
	stockMovements  []sqlc.StockMovement
	deliveryZones   map[uuid.UUID]sqlc.DeliveryZone
	customers       map[uuid.UUID]sqlc.Customer
	deliveries      map[uuid.UUID]sqlc.Delivery
	payments        map[uuid.UUID]sqlc.Payment
	nextOrderNumber int64
}

func newFakeOrderDB() *fakeOrderDB {
	return &fakeOrderDB{
		raceKeyOnce: make(map[string]bool),
		state: fakeOrderState{
			settings: sqlc.StoreSetting{
				ID:                       uuid.MustParse("01930000-0000-7000-8000-000000000001"),
				SingletonKey:             true,
				StoreName:                "Doceria Teste",
				OpeningHours:             []byte(`{"monday":{"open":"09:00","close":"18:00","closed":false},"tuesday":{"open":"09:00","close":"18:00","closed":false},"wednesday":{"open":"09:00","close":"18:00","closed":false},"thursday":{"open":"09:00","close":"18:00","closed":false},"friday":{"open":"09:00","close":"18:00","closed":false},"saturday":{"open":"09:00","close":"16:00","closed":false},"sunday":{"open":"09:00","close":"13:00","closed":true}}`),
				AcceptedPaymentMethods:   []string{"pix_online", "cartao_entrega", "dinheiro_entrega", "pagamento_retirada"},
				ManualStatus:             "open",
				AllowScheduling:          true,
				PixReservationTtlMinutes: 15,
				AutoHideOutOfStock:       true,
			},
			products:        make(map[uuid.UUID]sqlc.Product),
			variants:        make(map[uuid.UUID]sqlc.ProductVariant),
			recipes:         make(map[uuid.UUID]sqlc.Recipe),
			recipeItems:     make(map[uuid.UUID][]sqlc.RecipeItem),
			materials:       make(map[uuid.UUID]sqlc.Material),
			orders:          make(map[uuid.UUID]sqlc.Order),
			orderItems:      make(map[uuid.UUID][]sqlc.OrderItem),
			reservations:    make(map[uuid.UUID]sqlc.OrderStockReservation),
			idempotencyKeys: make(map[string]sqlc.OrderIdempotencyKey),
			deliveryZones:   make(map[uuid.UUID]sqlc.DeliveryZone),
			customers:       make(map[uuid.UUID]sqlc.Customer),
			deliveries:      make(map[uuid.UUID]sqlc.Delivery),
			payments:        make(map[uuid.UUID]sqlc.Payment),
			nextOrderNumber: 1000,
		},
	}
}

func cloneFakeOrderState(src fakeOrderState) fakeOrderState {
	dst := fakeOrderState{
		settings:        src.settings,
		products:        make(map[uuid.UUID]sqlc.Product, len(src.products)),
		variants:        make(map[uuid.UUID]sqlc.ProductVariant, len(src.variants)),
		recipes:         make(map[uuid.UUID]sqlc.Recipe, len(src.recipes)),
		recipeItems:     make(map[uuid.UUID][]sqlc.RecipeItem, len(src.recipeItems)),
		materials:       make(map[uuid.UUID]sqlc.Material, len(src.materials)),
		orders:          make(map[uuid.UUID]sqlc.Order, len(src.orders)),
		orderItems:      make(map[uuid.UUID][]sqlc.OrderItem, len(src.orderItems)),
		reservations:    make(map[uuid.UUID]sqlc.OrderStockReservation, len(src.reservations)),
		idempotencyKeys: make(map[string]sqlc.OrderIdempotencyKey, len(src.idempotencyKeys)),
		stockMovements:  append([]sqlc.StockMovement(nil), src.stockMovements...),
		deliveryZones:   make(map[uuid.UUID]sqlc.DeliveryZone, len(src.deliveryZones)),
		customers:       make(map[uuid.UUID]sqlc.Customer, len(src.customers)),
		deliveries:      make(map[uuid.UUID]sqlc.Delivery, len(src.deliveries)),
		payments:        make(map[uuid.UUID]sqlc.Payment, len(src.payments)),
		nextOrderNumber: src.nextOrderNumber,
	}
	for k, v := range src.products {
		dst.products[k] = v
	}
	for k, v := range src.variants {
		dst.variants[k] = v
	}
	for k, v := range src.recipes {
		dst.recipes[k] = v
	}
	for k, v := range src.recipeItems {
		dst.recipeItems[k] = append([]sqlc.RecipeItem(nil), v...)
	}
	for k, v := range src.materials {
		dst.materials[k] = v
	}
	for k, v := range src.orders {
		dst.orders[k] = v
	}
	for k, v := range src.orderItems {
		dst.orderItems[k] = append([]sqlc.OrderItem(nil), v...)
	}
	for k, v := range src.reservations {
		dst.reservations[k] = v
	}
	for k, v := range src.idempotencyKeys {
		dst.idempotencyKeys[k] = v
	}
	for k, v := range src.deliveryZones {
		dst.deliveryZones[k] = v
	}
	for k, v := range src.customers {
		dst.customers[k] = v
	}
	for k, v := range src.deliveries {
		dst.deliveries[k] = v
	}
	for k, v := range src.payments {
		dst.payments[k] = v
	}
	return dst
}

func (db *fakeOrderDB) runInTx(_ context.Context, fn func(q sqlc.Querier) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	snapshot := cloneFakeOrderState(db.state)
	if err := fn(&fakeOrderTx{db: db}); err != nil {
		db.state = snapshot
		return err
	}
	if db.failTxCommit != nil {
		db.state = snapshot
		return db.failTxCommit
	}
	return nil
}

// Implementação direta de leitura sem tx no fakeOrderDB (obtém mutex para leitura).
func (db *fakeOrderDB) GetStoreSettings(ctx context.Context) (sqlc.StoreSetting, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetStoreSettings(ctx)
}

func (db *fakeOrderDB) GetOrderIdempotencyKey(ctx context.Context, key string) (sqlc.OrderIdempotencyKey, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetOrderIdempotencyKey(ctx, key)
}

func (db *fakeOrderDB) GetOrderByID(ctx context.Context, id uuid.UUID) (sqlc.Order, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetOrderByID(ctx, id)
}

func (db *fakeOrderDB) ListOrderItemsByOrderID(ctx context.Context, id uuid.UUID) ([]sqlc.OrderItem, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListOrderItemsByOrderID(ctx, id)
}

func (db *fakeOrderDB) ListOrderItemsByOrderIDs(ctx context.Context, ids []uuid.UUID) ([]sqlc.OrderItem, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListOrderItemsByOrderIDs(ctx, ids)
}

func (db *fakeOrderDB) CountOrdersByFilter(ctx context.Context, arg sqlc.CountOrdersByFilterParams) (int64, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).CountOrdersByFilter(ctx, arg)
}

func (db *fakeOrderDB) ListOrders(ctx context.Context, arg sqlc.ListOrdersParams) ([]sqlc.Order, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListOrders(ctx, arg)
}

func (db *fakeOrderDB) GetLatestPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (sqlc.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetLatestPaymentByOrderID(ctx, orderID)
}

func (db *fakeOrderDB) ListLatestPaymentsByOrderIDs(ctx context.Context, orderIDs []uuid.UUID) ([]sqlc.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListLatestPaymentsByOrderIDs(ctx, orderIDs)
}

func (db *fakeOrderDB) GetDeliveryByOrderID(ctx context.Context, orderID uuid.UUID) (sqlc.Delivery, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).GetDeliveryByOrderID(ctx, orderID)
}

func (db *fakeOrderDB) ListDeliveriesByOrderIDs(ctx context.Context, orderIDs []uuid.UUID) ([]sqlc.Delivery, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return (&fakeOrderTx{db: db}).ListDeliveriesByOrderIDs(ctx, orderIDs)
}

type fakeOrderTx struct {
	sqlc.Querier
	db *fakeOrderDB
}

func (tx *fakeOrderTx) GetStoreSettings(_ context.Context) (sqlc.StoreSetting, error) {
	return tx.db.state.settings, nil
}

func (tx *fakeOrderTx) ListProductIDsByVariantIDs(_ context.Context, variantIDs []uuid.UUID) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{})
	out := make([]uuid.UUID, 0)
	for _, vid := range variantIDs {
		if v, ok := tx.db.state.variants[vid]; ok {
			if _, s := seen[v.ProductID]; !s {
				seen[v.ProductID] = struct{}{}
				out = append(out, v.ProductID)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i][:], out[j][:]) < 0 })
	return out, nil
}

func (tx *fakeOrderTx) ListProductsByIDsForKeyShare(_ context.Context, ids []uuid.UUID) ([]sqlc.Product, error) {
	out := make([]sqlc.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := tx.db.state.products[id]; ok {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i].ID[:], out[j].ID[:]) < 0 })
	return out, nil
}

func (tx *fakeOrderTx) ListProductVariantsByIDsForUpdate(_ context.Context, ids []uuid.UUID) ([]sqlc.ProductVariant, error) {
	out := make([]sqlc.ProductVariant, 0, len(ids))
	for _, id := range ids {
		if v, ok := tx.db.state.variants[id]; ok {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i].ID[:], out[j].ID[:]) < 0 })
	return out, nil
}

func (tx *fakeOrderTx) ListRecipesByVariantIDsForKeyShare(_ context.Context, variantIDs []uuid.UUID) ([]sqlc.Recipe, error) {
	set := make(map[uuid.UUID]struct{}, len(variantIDs))
	for _, id := range variantIDs {
		set[id] = struct{}{}
	}
	out := make([]sqlc.Recipe, 0)
	for _, r := range tx.db.state.recipes {
		if _, ok := set[r.ProductVariantID]; ok {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i].ID[:], out[j].ID[:]) < 0 })
	return out, nil
}

func (tx *fakeOrderTx) ListRecipeItemsByRecipeIDs(_ context.Context, recipeIDs []uuid.UUID) ([]sqlc.ListRecipeItemsByRecipeIDsRow, error) {
	out := make([]sqlc.ListRecipeItemsByRecipeIDsRow, 0)
	for _, rid := range recipeIDs {
		for _, ri := range tx.db.state.recipeItems[rid] {
			mat := tx.db.state.materials[ri.MaterialID]
			out = append(out, sqlc.ListRecipeItemsByRecipeIDsRow{
				ID:                        ri.ID,
				RecipeID:                  ri.RecipeID,
				MaterialID:                ri.MaterialID,
				QuantityMilli:             ri.QuantityMilli,
				SortOrder:                 ri.SortOrder,
				MaterialName:              mat.Name,
				MaterialBaseUnit:          mat.BaseUnit,
				MaterialAvgCostMicroCents: mat.AvgCostMicroCents,
			})
		}
	}
	return out, nil
}

func (tx *fakeOrderTx) ListMaterialsByIDsForUpdate(_ context.Context, ids []uuid.UUID) ([]sqlc.Material, error) {
	out := make([]sqlc.Material, 0, len(ids))
	for _, id := range ids {
		if m, ok := tx.db.state.materials[id]; ok {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i].ID[:], out[j].ID[:]) < 0 })
	return out, nil
}

func (tx *fakeOrderTx) UpdateProductVariantStockBalances(_ context.Context, arg sqlc.UpdateProductVariantStockBalancesParams) (sqlc.ProductVariant, error) {
	v, ok := tx.db.state.variants[arg.ID]
	if !ok {
		return sqlc.ProductVariant{}, pgx.ErrNoRows
	}
	v.CurrentStock = arg.CurrentStock
	v.ReservedStock = arg.ReservedStock
	tx.db.state.variants[arg.ID] = v
	return v, nil
}

func (tx *fakeOrderTx) UpdateMaterialStockBalances(_ context.Context, arg sqlc.UpdateMaterialStockBalancesParams) (sqlc.Material, error) {
	m, ok := tx.db.state.materials[arg.ID]
	if !ok {
		return sqlc.Material{}, pgx.ErrNoRows
	}
	m.CurrentStockMilli = arg.CurrentStockMilli
	m.ReservedStockMilli = arg.ReservedStockMilli
	tx.db.state.materials[arg.ID] = m
	return m, nil
}

func (tx *fakeOrderTx) GetOrderIdempotencyKey(_ context.Context, key string) (sqlc.OrderIdempotencyKey, error) {
	row, ok := tx.db.state.idempotencyKeys[key]
	if !ok {
		return sqlc.OrderIdempotencyKey{}, pgx.ErrNoRows
	}
	return row, nil
}

func (tx *fakeOrderTx) DeleteExpiredOrderIdempotencyKey(_ context.Context, arg sqlc.DeleteExpiredOrderIdempotencyKeyParams) (int64, error) {
	row, ok := tx.db.state.idempotencyKeys[arg.IdempotencyKey]
	if !ok || row.ExpiresAt.After(arg.ExpiresAt) {
		return 0, nil
	}
	delete(tx.db.state.idempotencyKeys, arg.IdempotencyKey)
	return 1, nil
}

func (tx *fakeOrderTx) CreateOrderIdempotencyKey(_ context.Context, arg sqlc.CreateOrderIdempotencyKeyParams) (sqlc.OrderIdempotencyKey, error) {
	if tx.db.raceKeyOnce[arg.IdempotencyKey] {
		tx.db.raceKeyOnce[arg.IdempotencyKey] = false
		return sqlc.OrderIdempotencyKey{}, pgx.ErrNoRows
	}
	if _, exists := tx.db.state.idempotencyKeys[arg.IdempotencyKey]; exists {
		return sqlc.OrderIdempotencyKey{}, pgx.ErrNoRows
	}
	row := sqlc.OrderIdempotencyKey{
		IdempotencyKey: arg.IdempotencyKey,
		RequestHash:    arg.RequestHash,
		OrderID:        arg.OrderID,
		CreatedAt:      time.Now().UTC(),
		ExpiresAt:      arg.ExpiresAt,
	}
	tx.db.state.idempotencyKeys[arg.IdempotencyKey] = row
	return row, nil
}

func (tx *fakeOrderTx) CreateOrder(_ context.Context, arg sqlc.CreateOrderParams) (sqlc.Order, error) {
	tx.db.state.nextOrderNumber++
	now := time.Now().UTC()
	row := sqlc.Order{
		ID:                   arg.ID,
		OrderNumber:          tx.db.state.nextOrderNumber,
		PublicToken:          arg.PublicToken,
		CustomerID:           arg.CustomerID,
		CustomerName:         arg.CustomerName,
		CustomerPhone:        arg.CustomerPhone,
		CustomerEmail:        arg.CustomerEmail,
		DeliveryAddress:      arg.DeliveryAddress,
		Origin:               arg.Origin,
		OrderType:            arg.OrderType,
		Status:               arg.Status,
		SubtotalCents:        arg.SubtotalCents,
		DeliveryFeeCents:     arg.DeliveryFeeCents,
		DiscountCents:        arg.DiscountCents,
		TotalCents:           arg.TotalCents,
		PaymentMethod:        arg.PaymentMethod,
		ChangeForCents:       arg.ChangeForCents,
		PaymentStatus:        arg.PaymentStatus,
		Notes:                arg.Notes,
		CancellationReason:   arg.CancellationReason,
		ScheduledFor:         arg.ScheduledFor,
		ReservationExpiresAt: arg.ReservationExpiresAt,
		CreatedBy:            arg.CreatedBy,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	tx.db.state.orders[row.ID] = row
	return row, nil
}

func (tx *fakeOrderTx) CreateOrderItem(_ context.Context, arg sqlc.CreateOrderItemParams) (sqlc.OrderItem, error) {
	row := sqlc.OrderItem{
		ID:                    arg.ID,
		OrderID:               arg.OrderID,
		ProductID:             arg.ProductID,
		ProductVariantID:      arg.ProductVariantID,
		ProductNameSnapshot:   arg.ProductNameSnapshot,
		VariantNameSnapshot:   arg.VariantNameSnapshot,
		ServiceTypeSnapshot:   arg.ServiceTypeSnapshot,
		PriceSnapshotCents:    arg.PriceSnapshotCents,
		UnitCostSnapshotCents: arg.UnitCostSnapshotCents,
		Quantity:              arg.Quantity,
		Notes:                 arg.Notes,
		CreatedAt:             time.Now().UTC(),
	}
	tx.db.state.orderItems[arg.OrderID] = append(tx.db.state.orderItems[arg.OrderID], row)
	return row, nil
}

func (tx *fakeOrderTx) CreateOrderStockReservation(_ context.Context, arg sqlc.CreateOrderStockReservationParams) (sqlc.OrderStockReservation, error) {
	now := time.Now().UTC()
	row := sqlc.OrderStockReservation{
		ID:         arg.ID,
		OrderID:    arg.OrderID,
		TargetType: arg.TargetType,
		TargetID:   arg.TargetID,
		Quantity:   arg.Quantity,
		Status:     arg.Status,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	tx.db.state.reservations[row.ID] = row
	return row, nil
}

func (tx *fakeOrderTx) GetOrderByID(_ context.Context, id uuid.UUID) (sqlc.Order, error) {
	row, ok := tx.db.state.orders[id]
	if !ok {
		return sqlc.Order{}, pgx.ErrNoRows
	}
	return row, nil
}

func (tx *fakeOrderTx) GetOrderByIDForUpdate(ctx context.Context, id uuid.UUID) (sqlc.Order, error) {
	return tx.GetOrderByID(ctx, id)
}

func (tx *fakeOrderTx) ListOrderItemsByOrderID(_ context.Context, orderID uuid.UUID) ([]sqlc.OrderItem, error) {
	items := tx.db.state.orderItems[orderID]
	return append([]sqlc.OrderItem(nil), items...), nil
}

func (tx *fakeOrderTx) ListOrderItemsByOrderIDs(_ context.Context, orderIDs []uuid.UUID) ([]sqlc.OrderItem, error) {
	var out []sqlc.OrderItem
	for _, oid := range orderIDs {
		out = append(out, tx.db.state.orderItems[oid]...)
	}
	return out, nil
}

func (tx *fakeOrderTx) ListOrderStockReservationsByOrderIDForUpdate(_ context.Context, orderID uuid.UUID) ([]sqlc.OrderStockReservation, error) {
	var out []sqlc.OrderStockReservation
	for _, r := range tx.db.state.reservations {
		if r.OrderID == orderID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TargetType != out[j].TargetType {
			return out[i].TargetType < out[j].TargetType
		}
		return bytes.Compare(out[i].TargetID[:], out[j].TargetID[:]) < 0
	})
	return out, nil
}

func (tx *fakeOrderTx) UpdateOrderStockReservationStatus(_ context.Context, arg sqlc.UpdateOrderStockReservationStatusParams) (sqlc.OrderStockReservation, error) {
	r, ok := tx.db.state.reservations[arg.ID]
	if !ok {
		return sqlc.OrderStockReservation{}, pgx.ErrNoRows
	}
	r.Status = arg.Status
	r.UpdatedAt = time.Now().UTC()
	tx.db.state.reservations[arg.ID] = r
	return r, nil
}

func (tx *fakeOrderTx) UpdateOrderState(_ context.Context, arg sqlc.UpdateOrderStateParams) (sqlc.Order, error) {
	o, ok := tx.db.state.orders[arg.ID]
	if !ok {
		return sqlc.Order{}, pgx.ErrNoRows
	}
	o.Status = arg.Status
	o.PaymentStatus = arg.PaymentStatus
	o.ReservationExpiresAt = arg.ReservationExpiresAt
	o.ConfirmedAt = arg.ConfirmedAt
	o.CancelledAt = arg.CancelledAt
	o.CancellationReason = arg.CancellationReason
	o.UpdatedAt = time.Now().UTC()
	tx.db.state.orders[arg.ID] = o
	return o, nil
}

func (tx *fakeOrderTx) CreateStockMovement(_ context.Context, arg sqlc.CreateStockMovementParams) (sqlc.StockMovement, error) {
	row := sqlc.StockMovement{
		ID:                arg.ID,
		TargetType:        arg.TargetType,
		TargetID:          arg.TargetID,
		MovementType:      arg.MovementType,
		QuantityDelta:     arg.QuantityDelta,
		BalanceAfter:      arg.BalanceAfter,
		UnitCostCents:     arg.UnitCostCents,
		TotalCostCents:    arg.TotalCostCents,
		Reason:            arg.Reason,
		OrderID:           arg.OrderID,
		ProductionBatchID: arg.ProductionBatchID,
		CreatedBy:         arg.CreatedBy,
		CreatedAt:         time.Now().UTC(),
	}
	tx.db.state.stockMovements = append(tx.db.state.stockMovements, row)
	return row, nil
}

func (tx *fakeOrderTx) filterOrders(status, origin, method, payStatus pgtype.Text, fromAt, toAt pgtype.Timestamptz) []sqlc.Order {
	out := make([]sqlc.Order, 0)
	for _, o := range tx.db.state.orders {
		if status.Valid && o.Status != status.String {
			continue
		}
		if origin.Valid && o.Origin != origin.String {
			continue
		}
		if method.Valid && o.PaymentMethod != method.String {
			continue
		}
		if payStatus.Valid && o.PaymentStatus != payStatus.String {
			continue
		}
		if fromAt.Valid && o.CreatedAt.Before(fromAt.Time) {
			continue
		}
		if toAt.Valid && o.CreatedAt.After(toAt.Time) {
			continue
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return bytes.Compare(out[i].ID[:], out[j].ID[:]) > 0
	})
	return out
}

func (tx *fakeOrderTx) CountOrdersByFilter(_ context.Context, arg sqlc.CountOrdersByFilterParams) (int64, error) {
	return int64(len(tx.filterOrders(arg.Status, arg.Origin, arg.PaymentMethod, arg.PaymentStatus, arg.FromAt, arg.ToAt))), nil
}

func (tx *fakeOrderTx) ListOrders(_ context.Context, arg sqlc.ListOrdersParams) ([]sqlc.Order, error) {
	all := tx.filterOrders(arg.Status, arg.Origin, arg.PaymentMethod, arg.PaymentStatus, arg.FromAt, arg.ToAt)
	off := int(arg.Offset)
	if off >= len(all) {
		return []sqlc.Order{}, nil
	}
	end := off + int(arg.Limit)
	if end > len(all) {
		end = len(all)
	}
	return all[off:end], nil
}

func (tx *fakeOrderTx) ListActiveDeliveryZones(_ context.Context) ([]sqlc.DeliveryZone, error) {
	out := make([]sqlc.DeliveryZone, 0, len(tx.db.state.deliveryZones))
	for _, z := range tx.db.state.deliveryZones {
		if z.Active {
			out = append(out, z)
		}
	}
	return out, nil
}

func (tx *fakeOrderTx) GetActiveCustomerByNormalizedPhone(_ context.Context, phone string) (sqlc.Customer, error) {
	for _, c := range tx.db.state.customers {
		if !c.AnonymizedAt.Valid && domain.NormalizePhoneDigits(c.Phone) == phone && phone != "" {
			return c, nil
		}
	}
	return sqlc.Customer{}, pgx.ErrNoRows
}

func (tx *fakeOrderTx) GetActiveCustomerByEmail(_ context.Context, email string) (sqlc.Customer, error) {
	for _, c := range tx.db.state.customers {
		if !c.AnonymizedAt.Valid && c.Email != "" && strings.EqualFold(c.Email, email) {
			return c, nil
		}
	}
	return sqlc.Customer{}, pgx.ErrNoRows
}

func (tx *fakeOrderTx) GetCustomerByID(_ context.Context, id uuid.UUID) (sqlc.Customer, error) {
	c, ok := tx.db.state.customers[id]
	if !ok {
		return sqlc.Customer{}, pgx.ErrNoRows
	}
	return c, nil
}

func (tx *fakeOrderTx) CreateCustomer(_ context.Context, arg sqlc.CreateCustomerParams) (sqlc.Customer, error) {
	now := time.Now().UTC()
	c := sqlc.Customer{
		ID:        arg.ID,
		Name:      arg.Name,
		Phone:     arg.Phone,
		Email:     arg.Email,
		Notes:     arg.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	tx.db.state.customers[c.ID] = c
	return c, nil
}

func (tx *fakeOrderTx) CreateCustomerIfNotExists(_ context.Context, arg sqlc.CreateCustomerIfNotExistsParams) (sqlc.Customer, error) {
	phoneDigits := domain.NormalizePhoneDigits(arg.Phone)
	for _, c := range tx.db.state.customers {
		if c.AnonymizedAt.Valid {
			continue
		}
		if phoneDigits != "" && domain.NormalizePhoneDigits(c.Phone) == phoneDigits {
			return sqlc.Customer{}, pgx.ErrNoRows
		}
		if arg.Email != "" && c.Email != "" && strings.EqualFold(c.Email, arg.Email) {
			return sqlc.Customer{}, pgx.ErrNoRows
		}
	}
	now := time.Now().UTC()
	c := sqlc.Customer{
		ID:        arg.ID,
		Name:      arg.Name,
		Phone:     arg.Phone,
		Email:     arg.Email,
		Notes:     arg.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	tx.db.state.customers[c.ID] = c
	return c, nil
}

func (tx *fakeOrderTx) CreateDelivery(_ context.Context, arg sqlc.CreateDeliveryParams) (sqlc.Delivery, error) {
	now := time.Now().UTC()
	d := sqlc.Delivery{
		ID:               arg.ID,
		OrderID:          arg.OrderID,
		DriverID:         arg.DriverID,
		DeliveryZoneID:   arg.DeliveryZoneID,
		AddressSnapshot:  arg.AddressSnapshot,
		Status:           arg.Status,
		FeeCents:         arg.FeeCents,
		EstimatedMinutes: arg.EstimatedMinutes,
		FailureReason:    arg.FailureReason,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	tx.db.state.deliveries[d.ID] = d
	return d, nil
}

func (tx *fakeOrderTx) GetDeliveryByOrderID(_ context.Context, orderID uuid.UUID) (sqlc.Delivery, error) {
	for _, d := range tx.db.state.deliveries {
		if d.OrderID == orderID {
			return d, nil
		}
	}
	return sqlc.Delivery{}, pgx.ErrNoRows
}

func (tx *fakeOrderTx) GetDeliveryByOrderIDForUpdate(ctx context.Context, orderID uuid.UUID) (sqlc.Delivery, error) {
	return tx.GetDeliveryByOrderID(ctx, orderID)
}

func (tx *fakeOrderTx) ListDeliveriesByOrderIDs(_ context.Context, orderIDs []uuid.UUID) ([]sqlc.Delivery, error) {
	set := make(map[uuid.UUID]struct{}, len(orderIDs))
	for _, id := range orderIDs {
		set[id] = struct{}{}
	}
	var out []sqlc.Delivery
	for _, d := range tx.db.state.deliveries {
		if _, ok := set[d.OrderID]; ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func (tx *fakeOrderTx) UpdateDeliveryStatus(_ context.Context, arg sqlc.UpdateDeliveryStatusParams) (sqlc.Delivery, error) {
	d, ok := tx.db.state.deliveries[arg.ID]
	if !ok {
		return sqlc.Delivery{}, pgx.ErrNoRows
	}
	d.Status = arg.Status
	d.FailureReason = arg.FailureReason
	d.DispatchedAt = arg.DispatchedAt
	d.DeliveredAt = arg.DeliveredAt
	d.UpdatedAt = time.Now().UTC()
	tx.db.state.deliveries[d.ID] = d
	return d, nil
}

func (tx *fakeOrderTx) CreatePayment(_ context.Context, arg sqlc.CreatePaymentParams) (sqlc.Payment, error) {
	now := time.Now().UTC()
	p := sqlc.Payment{
		ID:            arg.ID,
		OrderID:       arg.OrderID,
		Provider:      arg.Provider,
		Method:        arg.Method,
		Status:        arg.Status,
		AmountCents:   arg.AmountCents,
		Txid:          arg.Txid,
		ExternalRef:   arg.ExternalRef,
		QrCodePayload: arg.QrCodePayload,
		ExpiresAt:     arg.ExpiresAt,
		PaidAt:        arg.PaidAt,
		RefundedAt:    arg.RefundedAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	tx.db.state.payments[p.ID] = p
	return p, nil
}

func (tx *fakeOrderTx) GetLatestPaymentByOrderID(_ context.Context, orderID uuid.UUID) (sqlc.Payment, error) {
	var (
		best  sqlc.Payment
		found bool
	)
	for _, p := range tx.db.state.payments {
		if p.OrderID != orderID {
			continue
		}
		if !found || p.CreatedAt.After(best.CreatedAt) {
			best = p
			found = true
		}
	}
	if !found {
		return sqlc.Payment{}, pgx.ErrNoRows
	}
	return best, nil
}

func (tx *fakeOrderTx) ListLatestPaymentsByOrderIDs(ctx context.Context, orderIDs []uuid.UUID) ([]sqlc.Payment, error) {
	var out []sqlc.Payment
	for _, oid := range orderIDs {
		if p, err := tx.GetLatestPaymentByOrderID(ctx, oid); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func (tx *fakeOrderTx) ListPaidPaymentsByOrderIDForUpdate(_ context.Context, orderID uuid.UUID) ([]sqlc.Payment, error) {
	var out []sqlc.Payment
	for _, p := range tx.db.state.payments {
		if p.OrderID == orderID && p.Status == string(domain.PaymentRecordStatusPaid) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (tx *fakeOrderTx) MarkPaymentRefunded(_ context.Context, arg sqlc.MarkPaymentRefundedParams) (sqlc.Payment, error) {
	p, ok := tx.db.state.payments[arg.ID]
	if !ok {
		return sqlc.Payment{}, pgx.ErrNoRows
	}
	p.Status = string(domain.PaymentRecordStatusRefunded)
	p.RefundedAt = arg.RefundedAt
	p.UpdatedAt = time.Now().UTC()
	tx.db.state.payments[p.ID] = p
	return p, nil
}

func (tx *fakeOrderTx) ExpirePendingPaymentsByOrderID(_ context.Context, orderID uuid.UUID) error {
	for id, p := range tx.db.state.payments {
		if p.OrderID == orderID && p.Status == string(domain.PaymentRecordStatusPending) {
			p.Status = string(domain.PaymentRecordStatusExpired)
			p.UpdatedAt = time.Now().UTC()
			tx.db.state.payments[id] = p
		}
	}
	return nil
}

func (tx *fakeOrderTx) MarkNonPixPendingPaymentsPaidByOrderID(_ context.Context, arg sqlc.MarkNonPixPendingPaymentsPaidByOrderIDParams) error {
	for id, p := range tx.db.state.payments {
		if p.OrderID == arg.OrderID &&
			p.Status == string(domain.PaymentRecordStatusPending) &&
			p.Method != string(domain.PaymentMethodPixOnline) {
			p.Status = string(domain.PaymentRecordStatusPaid)
			p.PaidAt = arg.PaidAt
			p.UpdatedAt = time.Now().UTC()
			tx.db.state.payments[id] = p
		}
	}
	return nil
}

type seededOrderCatalog struct {
	readyProdID    uuid.UUID
	readyVarID     uuid.UUID
	madeProdID     uuid.UUID
	madeVarID      uuid.UUID
	matSugarID     uuid.UUID
	matChocolateID uuid.UUID
}

func seedFakeOrderCatalog(db *fakeOrderDB) seededOrderCatalog {
	catID := uuid.New()
	readyProdID := uuid.New()
	readyVarID := uuid.New()
	madeProdID := uuid.New()
	madeVarID := uuid.New()
	matSugarID := uuid.New()
	matChocolateID := uuid.New()
	readyRecID := uuid.New()
	madeRecID := uuid.New()

	db.state.materials[matSugarID] = sqlc.Material{
		ID:                 matSugarID,
		Name:               "Açúcar Refinado",
		BaseUnit:           "g",
		CurrentStockMilli:  1_000_000, // 1000g
		ReservedStockMilli: 0,
		MinStockMilli:      200_000, // 200g
		AvgCostMicroCents:  500_000, // 0.5 cent/g
		Active:             true,
	}
	db.state.materials[matChocolateID] = sqlc.Material{
		ID:                 matChocolateID,
		Name:               "Chocolate Belga",
		BaseUnit:           "g",
		CurrentStockMilli:  500_000, // 500g
		ReservedStockMilli: 0,
		MinStockMilli:      150_000,   // 150g
		AvgCostMicroCents:  9_000_000, // 9 cents/g
		Active:             true,
	}

	db.state.products[readyProdID] = sqlc.Product{
		ID:              readyProdID,
		CategoryID:      catID,
		Name:            "Brigadeiro Belga",
		Slug:            "brigadeiro-belga",
		ServiceType:     "pronta_entrega",
		Active:          true,
		AvailableOnline: true,
	}
	db.state.variants[readyVarID] = sqlc.ProductVariant{
		ID:           readyVarID,
		ProductID:    readyProdID,
		Name:         "Caixa com 6",
		PriceCents:   2990,
		CurrentStock: 10,
		MinStock:     4,
		Active:       true,
	}
	// Receita pronta-entrega (rendimento 2 caixas): 100g açúcar (50c) + 100g chocolate (900c) = 950c -> 475c/un
	db.state.recipes[readyRecID] = sqlc.Recipe{
		ID:               readyRecID,
		ProductVariantID: readyVarID,
		YieldUnits:       2,
	}
	db.state.recipeItems[readyRecID] = []sqlc.RecipeItem{
		{ID: uuid.New(), RecipeID: readyRecID, MaterialID: matSugarID, QuantityMilli: 100_000},
		{ID: uuid.New(), RecipeID: readyRecID, MaterialID: matChocolateID, QuantityMilli: 100_000},
	}

	db.state.products[madeProdID] = sqlc.Product{
		ID:              madeProdID,
		CategoryID:      catID,
		Name:            "Bolo Decorado",
		Slug:            "bolo-decorado",
		ServiceType:     "sob_encomenda",
		Active:          true,
		AvailableOnline: true,
	}
	db.state.variants[madeVarID] = sqlc.ProductVariant{
		ID:           madeVarID,
		ProductID:    madeProdID,
		Name:         "Pequeno 15cm",
		PriceCents:   12000,
		CurrentStock: 0,
		MinStock:     0,
		Active:       true,
	}
	// Receita sob encomenda (rendimento 2): 300g açúcar (150c) + 200g chocolate (1800c) = 1950c -> 975c/un
	db.state.recipes[madeRecID] = sqlc.Recipe{
		ID:               madeRecID,
		ProductVariantID: madeVarID,
		YieldUnits:       2,
	}
	db.state.recipeItems[madeRecID] = []sqlc.RecipeItem{
		{ID: uuid.New(), RecipeID: madeRecID, MaterialID: matSugarID, QuantityMilli: 300_000},
		{ID: uuid.New(), RecipeID: madeRecID, MaterialID: matChocolateID, QuantityMilli: 200_000},
	}

	zoneID := uuid.New()
	db.state.deliveryZones[zoneID] = sqlc.DeliveryZone{
		ID:               zoneID,
		Neighborhood:     "Centro",
		CepStart:         "01000000",
		CepEnd:           "01999999",
		FeeCents:         0,
		EstimatedMinutes: 30,
		Active:           true,
	}

	return seededOrderCatalog{
		readyProdID:    readyProdID,
		readyVarID:     readyVarID,
		madeProdID:     madeProdID,
		madeVarID:      madeVarID,
		matSugarID:     matSugarID,
		matChocolateID: matChocolateID,
	}
}

func defaultDeliveryAddress() *domain.DeliveryAddress {
	return &domain.DeliveryAddress{
		Street:       "Rua das Flores",
		Number:       "123",
		Complement:   "Apto 4",
		Neighborhood: "Centro",
		City:         "São Paulo",
		State:        "sp",
		ZipCode:      "01001-000",
		Reference:    "Portão azul",
	}
}

func TestNewOrderService_Validation(t *testing.T) {
	svc, err := NewOrderService(nil, nil, OrderServiceConfig{}, nil)
	assert.Nil(t, svc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires database pool")
}

func TestOrderService_CreatePublicOrder_ValidationAndStoreHours(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	pub := &recordedOrderEvents{}
	fixedNow := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

	svc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{}, nil)
	svc.nowFunc = func() time.Time { return fixedNow }
	ctx := context.Background()

	t.Run("rejects invalid idempotency key and missing/invalid fields", func(t *testing.T) {
		_, _, err := svc.CreatePublicOrder(ctx, "short", CreatePublicOrderInput{})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "Idempotency-Key")

		negChange := int64(-10)
		_, _, err = svc.CreatePublicOrder(ctx, "idem-key-00001", CreatePublicOrderInput{
			Type:           domain.OrderTypeDelivery,
			CustomerName:   "A",
			CustomerPhone:  "123",
			CustomerEmail:  "bad-email",
			PaymentMethod:  domain.PaymentMethodCashDelivery,
			ChangeForCents: &negChange,
			Items:          []OrderItemInput{},
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "customer_name")
		assert.Contains(t, domErr.Details, "customer_phone")
		assert.Contains(t, domErr.Details, "customer_email")
		assert.Contains(t, domErr.Details, "delivery_address")
		assert.Contains(t, domErr.Details, "change_for_cents")
		assert.Contains(t, domErr.Details, "items")
	})

	t.Run("rejects past scheduled_for", func(t *testing.T) {
		past := fixedNow.Add(-1 * time.Minute)
		_, _, err := svc.CreatePublicOrder(ctx, "idem-key-00002", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Ana Silva",
			CustomerPhone: "11999998888",
			PaymentMethod: domain.PaymentMethodPixOnline,
			ScheduledFor:  &past,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "scheduled_for")
	})

	t.Run("store closed blocks immediate order and allows scheduled when enabled", func(t *testing.T) {
		db.state.settings.ManualStatus = "closed"
		db.state.settings.AllowScheduling = true

		_, _, err := svc.CreatePublicOrder(ctx, "idem-key-00003", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Ana Silva",
			CustomerPhone: "11999998888",
			PaymentMethod: domain.PaymentMethodPixOnline,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)
		assert.Equal(t, "STORE_CLOSED", domErr.Details["reason"])
		assert.Equal(t, true, domErr.Details["allow_scheduling"])

		future := fixedNow.Add(24 * time.Hour)
		ord, replayed, err := svc.CreatePublicOrder(ctx, "idem-key-00004", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Ana Silva",
			CustomerPhone: "11999998888",
			PaymentMethod: domain.PaymentMethodPixOnline,
			ScheduledFor:  &future,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.NoError(t, err)
		assert.False(t, replayed)
		assert.Equal(t, domain.OrderStatusNew, ord.Status)

		// Se allow_scheduling = false, bloqueia mesmo com scheduled_for.
		db.state.settings.AllowScheduling = false
		_, _, err = svc.CreatePublicOrder(ctx, "idem-key-00005", CreatePublicOrderInput{
			Type:          domain.OrderTypePickup,
			CustomerName:  "Ana Silva",
			CustomerPhone: "11999998888",
			PaymentMethod: domain.PaymentMethodPixOnline,
			ScheduledFor:  &future,
			Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, "STORE_CLOSED", domErr.Details["reason"])
		assert.Equal(t, false, domErr.Details["allow_scheduling"])
	})

	t.Run("rejects payment method disabled in store_settings", func(t *testing.T) {
		db.state.settings.ManualStatus = "open"
		db.state.settings.AcceptedPaymentMethods = []string{"pix_online"}

		_, _, err := svc.CreatePublicOrder(ctx, "idem-key-00006", CreatePublicOrderInput{
			Type:            domain.OrderTypeDelivery,
			CustomerName:    "Ana Silva",
			CustomerPhone:   "11999998888",
			DeliveryAddress: defaultDeliveryAddress(),
			PaymentMethod:   domain.PaymentMethodCardDelivery,
			Items:           []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "payment_method")
	})
}

func TestOrderService_HybridReservationIdempotencyAndCostSnapshot(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	pub := &recordedOrderEvents{}
	fixedNow := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

	svc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{}, nil)
	svc.nowFunc = func() time.Time { return fixedNow }
	ctx := context.Background()

	input := CreatePublicOrderInput{
		Type:            domain.OrderTypeDelivery,
		CustomerName:    "Ana Paula",
		CustomerPhone:   "11988887777",
		CustomerEmail:   "ana@example.com",
		DeliveryAddress: defaultDeliveryAddress(),
		PaymentMethod:   domain.PaymentMethodPixOnline,
		Notes:           "Sem cartão",
		Items: []OrderItemInput{
			{ProductVariantID: cat.readyVarID, Quantity: 3, Notes: "Caixa 1"},
			{ProductVariantID: cat.readyVarID, Quantity: 2, Notes: "Caixa 2"}, // total 5 pronta_entrega
			{ProductVariantID: cat.madeVarID, Quantity: 1, Notes: "Parabéns"}, // 1 sob_encomenda (yield 2 -> ceil(300k/2)=150k, ceil(200k/2)=100k)
		},
	}

	ord, replayed, err := svc.CreatePublicOrder(ctx, "idem-hybrid-001", input)
	require.NoError(t, err)
	assert.False(t, replayed)
	assert.Equal(t, domain.OrderOriginWeb, ord.Origin)
	assert.Equal(t, domain.OrderTypeDelivery, ord.Type)
	assert.Equal(t, domain.OrderStatusNew, ord.Status)
	assert.Equal(t, domain.PaymentStatusPending, ord.PaymentStatus)
	// 5 * 2990 + 1 * 12000 = 14950 + 12000 = 26950
	assert.Equal(t, int64(26950), ord.SubtotalCents)
	assert.Equal(t, int64(26950), ord.TotalCents)
	require.NotNil(t, ord.ReservationExpiresAt)
	assert.Equal(t, fixedNow.Add(15*time.Minute), *ord.ReservationExpiresAt)
	require.NotNil(t, ord.DeliveryAddress)
	assert.Equal(t, "SP", ord.DeliveryAddress.State)

	// Snapshots de custo por item: ready = 475c, made = 975c
	require.Len(t, ord.Items, 3)
	assert.Equal(t, int64(475), ord.Items[0].UnitCostSnapshotCents)
	assert.Equal(t, int64(475), ord.Items[1].UnitCostSnapshotCents)
	assert.Equal(t, int64(975), ord.Items[2].UnitCostSnapshotCents)

	// Verifica reservas no banco (current intacto, reserved incrementado)
	assert.Equal(t, int32(10), db.state.variants[cat.readyVarID].CurrentStock)
	assert.Equal(t, int32(5), db.state.variants[cat.readyVarID].ReservedStock)
	assert.Equal(t, int64(1_000_000), db.state.materials[cat.matSugarID].CurrentStockMilli)
	assert.Equal(t, int64(150_000), db.state.materials[cat.matSugarID].ReservedStockMilli)
	assert.Equal(t, int64(500_000), db.state.materials[cat.matChocolateID].CurrentStockMilli)
	assert.Equal(t, int64(100_000), db.state.materials[cat.matChocolateID].ReservedStockMilli)
	assert.Len(t, pub.created, 1)

	// Replay idempotente: não duplica reserva nem evento
	replayedOrd, isReplay, err := svc.CreatePublicOrder(ctx, "idem-hybrid-001", input)
	require.NoError(t, err)
	assert.True(t, isReplay)
	assert.Equal(t, ord.ID, replayedOrd.ID)
	assert.Equal(t, int32(5), db.state.variants[cat.readyVarID].ReservedStock)
	assert.Len(t, pub.created, 1)

	// Conflito de idempotência com payload diferente
	diffInput := input
	diffInput.Notes = "Outro recado"
	_, _, err = svc.CreatePublicOrder(ctx, "idem-hybrid-001", diffInput)
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeConflict, domErr.Code)
	assert.Equal(t, "IDEMPOTENCY_KEY_CONFLICT", domErr.Details["reason"])

	// Estoque insuficiente faz rollback completo sem vazar reservas
	_, _, err = svc.CreatePublicOrder(ctx, "idem-shortage-001", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "João Pedro",
		CustomerPhone: "11977776666",
		PaymentMethod: domain.PaymentMethodPixOnline,
		Items: []OrderItemInput{
			{ProductVariantID: cat.readyVarID, Quantity: 6}, // só restam 5 disponíveis!
		},
	})
	require.Error(t, err)
	domErr, ok = domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeConflict, domErr.Code)
	assert.Equal(t, "INSUFFICIENT_STOCK", domErr.Details["reason"])
	assert.Equal(t, int32(5), db.state.variants[cat.readyVarID].ReservedStock)

	// Sob encomenda sem ficha técnica falha com 409
	noRecipeProdID := uuid.New()
	noRecipeVarID := uuid.New()
	db.state.products[noRecipeProdID] = sqlc.Product{
		ID:              noRecipeProdID,
		Name:            "Torta Especial",
		ServiceType:     "sob_encomenda",
		Active:          true,
		AvailableOnline: true,
	}
	db.state.variants[noRecipeVarID] = sqlc.ProductVariant{
		ID:         noRecipeVarID,
		ProductID:  noRecipeProdID,
		Name:       "Grande",
		PriceCents: 15000,
		Active:     true,
	}
	_, _, err = svc.CreatePublicOrder(ctx, "idem-norecipe-001", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "Maria",
		CustomerPhone: "11966665555",
		PaymentMethod: domain.PaymentMethodPixOnline,
		Items:         []OrderItemInput{{ProductVariantID: noRecipeVarID, Quantity: 1}},
	})
	require.Error(t, err)
	domErr, ok = domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeConflict, domErr.Code)
}

func TestOrderService_ConfirmCancelAndStockLow(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	pub := &recordedOrderEvents{}
	fixedNow := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

	svc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{}, nil)
	svc.nowFunc = func() time.Time { return fixedNow }
	ctx := context.Background()
	actorID := uuid.New()

	// 1. Cria pedido Pix que vai derrubar estoque da variante abaixo/igual ao mínimo (10 - 7 = 3 <= min 4)
	ord1, _, err := svc.CreatePublicOrder(ctx, "idem-confirm-001", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "Carla",
		CustomerPhone: "11911112222",
		PaymentMethod: domain.PaymentMethodPixOnline,
		Items: []OrderItemInput{
			{ProductVariantID: cat.readyVarID, Quantity: 7},
			{ProductVariantID: cat.madeVarID, Quantity: 3}, // 3/2: sugar ceil(900k/2)=450k, choc ceil(600k/2)=300k
		},
	})
	require.NoError(t, err)

	// Token tracking check (constante-time)
	tracked, err := svc.GetPublicOrder(ctx, ord1.ID, ord1.PublicToken)
	require.NoError(t, err)
	assert.Equal(t, ord1.ID, tracked.ID)

	_, err = svc.GetPublicOrder(ctx, ord1.ID, "wrong-token")
	require.Error(t, err)
	domErr, _ := domain.AsDomainError(err)
	assert.Equal(t, domain.CodeForbidden, domErr.Code)

	// Confirmar pedido -> baixa definitiva + saida_pedido + pago + stock.low
	confirmed, err := svc.UpdateOrderStatus(ctx, actorID, ord1.ID, UpdateOrderStatusInput{
		Status: domain.OrderStatusConfirmed,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusConfirmed, confirmed.Status)
	assert.Equal(t, domain.PaymentStatusPaid, confirmed.PaymentStatus)
	assert.Nil(t, confirmed.ReservationExpiresAt)
	require.NotNil(t, confirmed.ConfirmedAt)
	// Variant stock: current 10-7=3, reserved 7-7=0 -> avail 3 <= min 4 -> alerta!
	assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)
	assert.Equal(t, int32(0), db.state.variants[cat.readyVarID].ReservedStock)
	// Chocolate stock: 500k - 300k = 200k (> min 150k); Açúcar: 1000k - 450k = 550k (> min 200k)
	assert.Equal(t, int64(200_000), db.state.materials[cat.matChocolateID].CurrentStockMilli)
	assert.Equal(t, int64(0), db.state.materials[cat.matChocolateID].ReservedStockMilli)
	assert.Len(t, confirmed.LowStockAlerts, 1)
	assert.Equal(t, domain.StockTargetProductVariant, confirmed.LowStockAlerts[0].TargetType)
	assert.Len(t, pub.stock, 1)
	assert.Len(t, pub.updated, 1)
	assert.Len(t, db.state.stockMovements, 3) // 1 variant + 2 materials

	// Avança para em_preparo e cancela com LOSS (descarte)
	_, err = svc.UpdateOrderStatus(ctx, actorID, ord1.ID, UpdateOrderStatusInput{Status: domain.OrderStatusInPreparation})
	require.NoError(t, err)

	lossAction := domain.CancelStockActionLoss
	cancelledLoss, err := svc.CancelOrder(ctx, actorID, ord1.ID, CancelOrderInput{
		Reason:      "Cliente desistiu após bolo ir ao forno",
		StockAction: &lossAction,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusCancelled, cancelledLoss.Status)
	assert.Equal(t, domain.PaymentStatusRefunded, cancelledLoss.PaymentStatus)
	// Saldo físico permanece baixado (3, 550k, 200k), mas há movimentações de estorno + perda
	assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)
	assert.Equal(t, int64(200_000), db.state.materials[cat.matChocolateID].CurrentStockMilli)
	assert.Len(t, db.state.stockMovements, 3+6) // + (estorno + perda) * 3 alvos

	// 2. Cria pedido admin no balcão (produto com available_online=false permitido) e cancela em confirmado com RESTOCK
	p := db.state.products[cat.readyProdID]
	p.AvailableOnline = false
	db.state.products[cat.readyProdID] = p

	admOrd, err := svc.CreateAdminOrder(ctx, actorID, CreateAdminOrderInput{
		Origin:           domain.OrderOriginCounter,
		Type:             domain.OrderTypePickup,
		CustomerName:     "Balcão",
		PaymentMethod:    domain.PaymentMethodPickupPayment,
		DeliveryFeeCents: 0,
		DiscountCents:    90,
		Items:            []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 2}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(2*2990-90), admOrd.TotalCents)

	_, err = svc.UpdateOrderStatus(ctx, actorID, admOrd.ID, UpdateOrderStatusInput{Status: domain.OrderStatusConfirmed})
	require.NoError(t, err)
	assert.Equal(t, int32(1), db.state.variants[cat.readyVarID].CurrentStock)

	// Cancela em confirmado: loss deve falhar, restock (default) devolve para 3
	_, err = svc.CancelOrder(ctx, actorID, admOrd.ID, CancelOrderInput{StockAction: &lossAction})
	require.Error(t, err)

	restockedOrd, err := svc.CancelOrder(ctx, actorID, admOrd.ID, CancelOrderInput{Reason: "Erro no caixa"})
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusCancelled, restockedOrd.Status)
	assert.Equal(t, domain.PaymentStatusPending, restockedOrd.PaymentStatus) // pagamento_retirada ainda não pago
	assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)

	// 3. Cria pedido em novo e cancela -> apenas libera reserva sem gerar movimentação extra
	movsBefore := len(db.state.stockMovements)
	ordNew, err := svc.CreateAdminOrder(ctx, actorID, CreateAdminOrderInput{
		Origin:        domain.OrderOriginWhatsApp,
		Type:          domain.OrderTypePickup,
		CustomerName:  "WhatsApp",
		PaymentMethod: domain.PaymentMethodPickupPayment,
		Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
	})
	require.NoError(t, err)
	assert.Equal(t, int32(1), db.state.variants[cat.readyVarID].ReservedStock)

	_, err = svc.CancelOrder(ctx, actorID, ordNew.ID, CancelOrderInput{Reason: "Desistência"})
	require.NoError(t, err)
	assert.Equal(t, int32(0), db.state.variants[cat.readyVarID].ReservedStock)
	assert.Equal(t, int32(3), db.state.variants[cat.readyVarID].CurrentStock)
	assert.Equal(t, movsBefore, len(db.state.stockMovements))

	// Listagem com filtros
	cancelStatus := domain.OrderStatusCancelled
	listed, meta, err := svc.ListOrders(ctx, OrderListFilter{Status: &cancelStatus}, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(3), meta.TotalItems)
	assert.Len(t, listed, 3)

	got, err := svc.GetOrder(ctx, ord1.ID)
	require.NoError(t, err)
	assert.Equal(t, ord1.ID, got.ID)
}

func TestOrderService_CashChangeValidation(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	svc := newOrderServiceWithQuerier(db, db.runInTx, nil, OrderServiceConfig{}, nil)
	ctx := context.Background()

	// Total é 2990; change_for_cents = 2500 deve falhar
	lowChange := int64(2500)
	_, _, err := svc.CreatePublicOrder(ctx, "idem-change-001", CreatePublicOrderInput{
		Type:            domain.OrderTypeDelivery,
		CustomerName:    "Marcos",
		CustomerPhone:   "11955554444",
		DeliveryAddress: defaultDeliveryAddress(),
		PaymentMethod:   domain.PaymentMethodCashDelivery,
		ChangeForCents:  &lowChange,
		Items:           []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
	})
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeValidation, domErr.Code)
	assert.Contains(t, domErr.Details, "change_for_cents")

	// change_for_cents = 5000 >= 2990 funciona e não define reservation_expires_at
	okChange := int64(5000)
	ord, _, err := svc.CreatePublicOrder(ctx, "idem-change-002", CreatePublicOrderInput{
		Type:            domain.OrderTypeDelivery,
		CustomerName:    "Marcos",
		CustomerPhone:   "11955554444",
		DeliveryAddress: defaultDeliveryAddress(),
		PaymentMethod:   domain.PaymentMethodCashDelivery,
		ChangeForCents:  &okChange,
		Items:           []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
	})
	require.NoError(t, err)
	require.NotNil(t, ord.ChangeForCents)
	assert.Equal(t, int64(5000), *ord.ChangeForCents)
	assert.Nil(t, ord.ReservationExpiresAt)
}

func TestOrderService_CancelPublicOrder(t *testing.T) {
	db := newFakeOrderDB()
	cat := seedFakeOrderCatalog(db)
	pub := &recordedOrderEvents{}
	svc := newOrderServiceWithQuerier(db, db.runInTx, pub, OrderServiceConfig{}, nil)
	ctx := context.Background()

	ord, _, err := svc.CreatePublicOrder(ctx, "idem-pub-cancel-001", CreatePublicOrderInput{
		Type:            domain.OrderTypeDelivery,
		CustomerName:    "Clara Lima",
		CustomerPhone:   "11977776666",
		DeliveryAddress: defaultDeliveryAddress(),
		PaymentMethod:   domain.PaymentMethodPixOnline,
		Items:           []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 2}},
	})
	require.NoError(t, err)
	assert.Equal(t, int32(2), db.state.variants[cat.readyVarID].ReservedStock)

	// Token inválido deve retornar 403 Forbidden sem alterar estoque.
	_, err = svc.CancelPublicOrder(ctx, ord.ID, "wrong-public-token", "Desisti")
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeForbidden, domErr.Code)
	assert.Equal(t, int32(2), db.state.variants[cat.readyVarID].ReservedStock)

	// Cancelamento público em status novo libera reservas, cancela pedido e publica SSE.
	cancelled, err := svc.CancelPublicOrder(ctx, ord.ID, ord.PublicToken, "Mudei de ideia")
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusCancelled, cancelled.Status)
	assert.Equal(t, "Mudei de ideia", cancelled.CancellationReason)
	assert.Nil(t, cancelled.ReservationExpiresAt)
	assert.Equal(t, int32(0), db.state.variants[cat.readyVarID].ReservedStock)
	require.Len(t, pub.updated, 1)
	assert.Equal(t, domain.OrderStatusCancelled, pub.updated[0].Status)

	// Pedido já confirmado não pode ser cancelado pelo cliente (409 Conflict).
	ord2, _, err := svc.CreatePublicOrder(ctx, "idem-pub-cancel-002", CreatePublicOrderInput{
		Type:          domain.OrderTypePickup,
		CustomerName:  "Clara Lima",
		CustomerPhone: "11977776666",
		PaymentMethod: domain.PaymentMethodPickupPayment,
		Items:         []OrderItemInput{{ProductVariantID: cat.readyVarID, Quantity: 1}},
	})
	require.NoError(t, err)

	_, err = svc.UpdateOrderStatus(ctx, uuid.New(), ord2.ID, UpdateOrderStatusInput{
		Status: domain.OrderStatusConfirmed,
	})
	require.NoError(t, err)

	_, err = svc.CancelPublicOrder(ctx, ord2.ID, ord2.PublicToken, "Tentei cancelar depois")
	require.Error(t, err)
	domErr, ok = domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeConflict, domErr.Code)
}
