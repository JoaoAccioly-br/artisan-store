package domain_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

func TestOrderEnumsAndParsers(t *testing.T) {
	t.Run("OrderOrigin", func(t *testing.T) {
		valid := []domain.OrderOrigin{
			domain.OrderOriginWeb,
			domain.OrderOriginCounter,
			domain.OrderOriginPhone,
			domain.OrderOriginWhatsApp,
		}
		for _, o := range valid {
			assert.True(t, o.IsValid())
			parsed, err := domain.ParseOrderOrigin(" " + string(o) + " ")
			require.NoError(t, err)
			assert.Equal(t, o, parsed)
			assert.Equal(t, o != domain.OrderOriginWeb, o.IsAdminOrigin())
		}

		assert.False(t, domain.OrderOrigin("ifood").IsValid())
		_, err := domain.ParseOrderOrigin("ifood")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "origin")
	})

	t.Run("OrderType", func(t *testing.T) {
		assert.True(t, domain.OrderTypeDelivery.IsValid())
		assert.True(t, domain.OrderTypePickup.IsValid())
		assert.False(t, domain.OrderType("correios").IsValid())

		parsed, err := domain.ParseOrderType(" ENTREGA ")
		require.NoError(t, err)
		assert.Equal(t, domain.OrderTypeDelivery, parsed)

		_, err = domain.ParseOrderType("drone")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "type")
	})

	t.Run("OrderStatus", func(t *testing.T) {
		for _, s := range domain.AllOrderStatuses {
			assert.True(t, s.IsValid())
			parsed, err := domain.ParseOrderStatus(" " + string(s) + " ")
			require.NoError(t, err)
			assert.Equal(t, s, parsed)

			expectedTerminal := s == domain.OrderStatusDelivered || s == domain.OrderStatusPickedUp || s == domain.OrderStatusCancelled
			assert.Equal(t, expectedTerminal, s.IsTerminal())
		}

		assert.False(t, domain.OrderStatus("arquivado").IsValid())
		_, err := domain.ParseOrderStatus("arquivado")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "status")
	})

	t.Run("PaymentStatus", func(t *testing.T) {
		for _, p := range []domain.PaymentStatus{
			domain.PaymentStatusPending,
			domain.PaymentStatusPaid,
			domain.PaymentStatusRefunded,
			domain.PaymentStatusExpired,
		} {
			assert.True(t, p.IsValid())
			parsed, err := domain.ParsePaymentStatus(" " + string(p) + " ")
			require.NoError(t, err)
			assert.Equal(t, p, parsed)
		}

		assert.False(t, domain.PaymentStatus("cancelado").IsValid())
		_, err := domain.ParsePaymentStatus("cancelado")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "payment_status")
	})

	t.Run("ParsePaymentMethod", func(t *testing.T) {
		for _, m := range []domain.PaymentMethod{
			domain.PaymentMethodPixOnline,
			domain.PaymentMethodCardDelivery,
			domain.PaymentMethodCashDelivery,
			domain.PaymentMethodPickupPayment,
		} {
			parsed, err := domain.ParsePaymentMethod(" " + string(m) + " ")
			require.NoError(t, err)
			assert.Equal(t, m, parsed)
		}

		_, err := domain.ParsePaymentMethod("cripto")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "payment_method")
	})

	t.Run("CancelStockAction", func(t *testing.T) {
		for _, a := range []domain.CancelStockAction{
			domain.CancelStockActionRestock,
			domain.CancelStockActionLoss,
		} {
			assert.True(t, a.IsValid())
			parsed, err := domain.ParseCancelStockAction(" " + string(a) + " ")
			require.NoError(t, err)
			assert.Equal(t, a, parsed)
		}

		assert.False(t, domain.CancelStockAction("ignore").IsValid())
		_, err := domain.ParseCancelStockAction("ignore")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "stock_action")
	})
}

func TestOrderStateMachine_ExhaustiveMatrix(t *testing.T) {
	expectedValid := map[domain.OrderType]map[domain.OrderStatus]map[domain.OrderStatus]bool{
		domain.OrderTypeDelivery: {
			domain.OrderStatusNew: {
				domain.OrderStatusConfirmed: true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusConfirmed: {
				domain.OrderStatusInPreparation: true,
				domain.OrderStatusCancelled:     true,
			},
			domain.OrderStatusInPreparation: {
				domain.OrderStatusReady:     true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusReady: {
				domain.OrderStatusOutForDelivery: true,
				domain.OrderStatusCancelled:      true,
			},
			domain.OrderStatusOutForDelivery: {
				domain.OrderStatusDelivered: true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusDelivered: {},
			domain.OrderStatusPickedUp:  {},
			domain.OrderStatusCancelled: {},
		},
		domain.OrderTypePickup: {
			domain.OrderStatusNew: {
				domain.OrderStatusConfirmed: true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusConfirmed: {
				domain.OrderStatusInPreparation: true,
				domain.OrderStatusCancelled:     true,
			},
			domain.OrderStatusInPreparation: {
				domain.OrderStatusReady:     true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusReady: {
				domain.OrderStatusPickedUp:  true,
				domain.OrderStatusCancelled: true,
			},
			domain.OrderStatusOutForDelivery: {},
			domain.OrderStatusDelivered:      {},
			domain.OrderStatusPickedUp:       {},
			domain.OrderStatusCancelled:      {},
		},
	}

	for _, orderType := range domain.AllOrderTypes {
		for _, from := range domain.AllOrderStatuses {
			for _, to := range domain.AllOrderStatuses {
				wantValid := expectedValid[orderType][from][to]
				gotValid := domain.CanTransitionOrderStatus(orderType, from, to)
				assert.Equal(t, wantValid, gotValid, "type=%s from=%s to=%s", orderType, from, to)

				err := domain.ValidateOrderTransition(orderType, from, to)
				if wantValid {
					assert.NoError(t, err, "expected valid transition type=%s from=%s to=%s", orderType, from, to)
				} else {
					require.Error(t, err, "expected error for type=%s from=%s to=%s", orderType, from, to)
					domErr, ok := domain.AsDomainError(err)
					require.True(t, ok)
					assert.Equal(t, domain.CodeConflict, domErr.Code)
					assert.Equal(t, "ORDER_INVALID_TRANSITION", domErr.Details["reason"])
					assert.Equal(t, string(from), domErr.Details["from_status"])
					assert.Equal(t, string(to), domErr.Details["to_status"])
					assert.Equal(t, string(orderType), domErr.Details["order_type"])
				}
			}
		}
	}
}

func TestOrderStateMachine_AllowedNextAndInvalidInputs(t *testing.T) {
	nextDeliveryReady := domain.AllowedNextOrderStatuses(domain.OrderTypeDelivery, domain.OrderStatusReady)
	assert.Equal(t, []domain.OrderStatus{domain.OrderStatusOutForDelivery, domain.OrderStatusCancelled}, nextDeliveryReady)
	// Verifica que mutar o slice retornado não afeta o mapa interno.
	nextDeliveryReady[0] = domain.OrderStatusCancelled
	assert.Equal(t, []domain.OrderStatus{domain.OrderStatusOutForDelivery, domain.OrderStatusCancelled},
		domain.AllowedNextOrderStatuses(domain.OrderTypeDelivery, domain.OrderStatusReady))

	assert.Equal(t, []domain.OrderStatus{domain.OrderStatusPickedUp, domain.OrderStatusCancelled},
		domain.AllowedNextOrderStatuses(domain.OrderTypePickup, domain.OrderStatusReady))
	assert.Empty(t, domain.AllowedNextOrderStatuses(domain.OrderTypeDelivery, domain.OrderStatusDelivered))
	assert.Nil(t, domain.AllowedNextOrderStatuses(domain.OrderType("invalido"), domain.OrderStatusNew))

	assert.False(t, domain.CanTransitionOrderStatus(domain.OrderType("invalido"), domain.OrderStatusNew, domain.OrderStatusConfirmed))
	assert.False(t, domain.CanTransitionOrderStatus(domain.OrderTypeDelivery, domain.OrderStatus("x"), domain.OrderStatusConfirmed))

	err := domain.ValidateOrderTransition(domain.OrderType("invalido"), domain.OrderStatusNew, domain.OrderStatusConfirmed)
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeValidation, domErr.Code)

	err = domain.ValidateOrderTransition(domain.OrderTypeDelivery, domain.OrderStatus("x"), domain.OrderStatusConfirmed)
	require.Error(t, err)
	domErr, ok = domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeValidation, domErr.Code)
}

func TestResolveCancelStockAction(t *testing.T) {
	restock := domain.CancelStockActionRestock
	loss := domain.CancelStockActionLoss
	invalid := domain.CancelStockAction("discard")

	t.Run("novo releases reservation and rejects loss", func(t *testing.T) {
		act, err := domain.ResolveCancelStockAction(domain.OrderStatusNew, nil)
		require.NoError(t, err)
		assert.Equal(t, domain.CancelStockAction(""), act)

		act, err = domain.ResolveCancelStockAction(domain.OrderStatusNew, &restock)
		require.NoError(t, err)
		assert.Equal(t, domain.CancelStockAction(""), act)

		_, err = domain.ResolveCancelStockAction(domain.OrderStatusNew, &loss)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("confirmado defaults to restock and rejects loss", func(t *testing.T) {
		act, err := domain.ResolveCancelStockAction(domain.OrderStatusConfirmed, nil)
		require.NoError(t, err)
		assert.Equal(t, domain.CancelStockActionRestock, act)

		act, err = domain.ResolveCancelStockAction(domain.OrderStatusConfirmed, &restock)
		require.NoError(t, err)
		assert.Equal(t, domain.CancelStockActionRestock, act)

		_, err = domain.ResolveCancelStockAction(domain.OrderStatusConfirmed, &loss)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("in preparation, ready and out for delivery allow both restock and loss", func(t *testing.T) {
		for _, status := range []domain.OrderStatus{
			domain.OrderStatusInPreparation,
			domain.OrderStatusReady,
			domain.OrderStatusOutForDelivery,
		} {
			act, err := domain.ResolveCancelStockAction(status, nil)
			require.NoError(t, err)
			assert.Equal(t, domain.CancelStockActionRestock, act)

			act, err = domain.ResolveCancelStockAction(status, &restock)
			require.NoError(t, err)
			assert.Equal(t, domain.CancelStockActionRestock, act)

			act, err = domain.ResolveCancelStockAction(status, &loss)
			require.NoError(t, err)
			assert.Equal(t, domain.CancelStockActionLoss, act)

			_, err = domain.ResolveCancelStockAction(status, &invalid)
			require.Error(t, err)
		}
	})

	t.Run("terminal states return conflict", func(t *testing.T) {
		for _, status := range []domain.OrderStatus{
			domain.OrderStatusDelivered,
			domain.OrderStatusPickedUp,
			domain.OrderStatusCancelled,
		} {
			_, err := domain.ResolveCancelStockAction(status, nil)
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeConflict, domErr.Code)
		}
	})
}

func TestValidateOrderPaymentMethod(t *testing.T) {
	change5000 := int64(5000)
	change2000 := int64(2000)
	change1999 := int64(1999)

	// Combinações válidas
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypeDelivery, domain.PaymentMethodPixOnline, nil, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypeDelivery, domain.PaymentMethodCardDelivery, nil, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypeDelivery, domain.PaymentMethodCashDelivery, nil, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypeDelivery, domain.PaymentMethodCashDelivery, &change2000, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypeDelivery, domain.PaymentMethodCashDelivery, &change5000, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypePickup, domain.PaymentMethodPixOnline, nil, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypePickup, domain.PaymentMethodPickupPayment, nil, 2000))
	assert.NoError(t, domain.ValidateOrderPaymentMethod(domain.OrderTypePickup, domain.PaymentMethodPickupPayment, &change5000, 2000))

	// Combinações inválidas
	invalidCases := []struct {
		name      string
		orderType domain.OrderType
		method    domain.PaymentMethod
		change    *int64
		total     int64
		detailKey string
	}{
		{"invalid order type", domain.OrderType("x"), domain.PaymentMethodPixOnline, nil, 2000, "type"},
		{"invalid payment method", domain.OrderTypeDelivery, domain.PaymentMethod("boleto"), nil, 2000, "payment_method"},
		{"pickup payment on delivery", domain.OrderTypeDelivery, domain.PaymentMethodPickupPayment, nil, 2000, "payment_method"},
		{"card delivery on pickup", domain.OrderTypePickup, domain.PaymentMethodCardDelivery, nil, 2000, "payment_method"},
		{"cash delivery on pickup", domain.OrderTypePickup, domain.PaymentMethodCashDelivery, nil, 2000, "payment_method"},
		{"change on pix", domain.OrderTypeDelivery, domain.PaymentMethodPixOnline, &change5000, 2000, "change_for_cents"},
		{"change on card", domain.OrderTypeDelivery, domain.PaymentMethodCardDelivery, &change5000, 2000, "change_for_cents"},
		{"change less than total", domain.OrderTypeDelivery, domain.PaymentMethodCashDelivery, &change1999, 2000, "change_for_cents"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			err := domain.ValidateOrderPaymentMethod(tc.orderType, tc.method, tc.change, tc.total)
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeValidation, domErr.Code)
			assert.Contains(t, domErr.Details, tc.detailKey)
		})
	}
}

func TestCalculateRecipeUnitCostCents(t *testing.T) {
	items := []domain.RecipeItem{
		{
			ID:                uuid.New(),
			MaterialID:        uuid.New(),
			QuantityMilli:     150_000, // 150g * 500_000 micro-cents/g = 75 centavos
			AvgCostMicroCents: 500_000,
		},
		{
			ID:                uuid.New(),
			MaterialID:        uuid.New(),
			QuantityMilli:     100_000, // 100g * 9_000_000 micro-cents/g = 900 centavos
			AvgCostMicroCents: 9_000_000,
		},
	}

	// Total = 975 centavos; rendimento = 2 -> 487.5 centavos -> half-up = 488
	unitCost, err := domain.CalculateRecipeUnitCostCents(items, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(488), unitCost)

	// Rendimento 0 retorna erro de validação
	_, err = domain.CalculateRecipeUnitCostCents(items, 0)
	require.Error(t, err)
	domErr, ok := domain.AsDomainError(err)
	require.True(t, ok)
	assert.Equal(t, domain.CodeValidation, domErr.Code)
}

func TestPublicTokenAndOrderItemHelpers(t *testing.T) {
	tok1, err := domain.GeneratePublicToken()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(tok1), 32)

	tok2, err := domain.GeneratePublicToken()
	require.NoError(t, err)
	assert.NotEqual(t, tok1, tok2)

	assert.True(t, domain.VerifyPublicToken(tok1, tok1))
	assert.False(t, domain.VerifyPublicToken(tok1, tok2))
	assert.False(t, domain.VerifyPublicToken("", tok1))
	assert.False(t, domain.VerifyPublicToken(tok1, ""))

	item := domain.OrderItem{
		PriceSnapshotCents: 1590,
		Quantity:           3,
	}
	assert.Equal(t, int64(4770), item.LineTotalCents())
}

func TestOrderDomainErrorConstructors(t *testing.T) {
	errStore := domain.NewStoreClosedError("Loja fechada agora", true)
	assert.Equal(t, domain.CodeConflict, errStore.Code)
	assert.Equal(t, "STORE_CLOSED", errStore.Details["reason"])
	assert.Equal(t, true, errStore.Details["allow_scheduling"])

	errStock := domain.NewInsufficientStockError("Estoque insuficiente", []map[string]any{{"target": "variant"}})
	assert.Equal(t, domain.CodeConflict, errStock.Code)
	assert.Equal(t, "INSUFFICIENT_STOCK", errStock.Details["reason"])
	assert.Contains(t, errStock.Details, "shortages")

	errIdemp := domain.NewIdempotencyConflictError("Chave reutilizada")
	assert.Equal(t, domain.CodeConflict, errIdemp.Code)
	assert.Equal(t, "IDEMPOTENCY_KEY_CONFLICT", errIdemp.Details["reason"])

	errCustom := domain.NewConflictWithDetailsError("Conflito", map[string]any{"k": "v"})
	assert.Equal(t, domain.CodeConflict, errCustom.Code)
	assert.Equal(t, "v", errCustom.Details["k"])
}
