import { describe, expect, it } from 'vitest'
import {
  filterPaymentMethodsForOrderType,
  isPaymentMethodCompatible,
  parseScheduledForToIso,
  validateCheckoutInput,
  type CheckoutFormInput,
  type CheckoutValidationContext,
} from '~/utils/checkout'
import { buildCartFingerprint, resolveOrderIdempotencyKey } from '~/utils/idempotency'

function makeForm(overrides: Partial<CheckoutFormInput> = {}): CheckoutFormInput {
  return {
    type: 'entrega',
    customer_name: 'Ana Souza',
    customer_phone: '(11) 99999-8888',
    customer_email: 'ana@exemplo.com',
    delivery_address: {
      street: 'Rua das Flores',
      number: '123',
      complement: 'Apto 42',
      neighborhood: 'Centro',
      city: 'São Paulo',
      state: 'sp',
      zip_code: '01001-000',
      reference: '',
    },
    payment_method: 'pix_online',
    change_for_cents: null,
    notes: '',
    is_scheduled: false,
    scheduled_for: '',
    ...overrides,
  }
}

function makeContext(
  overrides: Partial<CheckoutValidationContext> = {},
): CheckoutValidationContext {
  return {
    isOpenNow: true,
    allowScheduling: true,
    acceptedPaymentMethods: [
      'pix_online',
      'cartao_entrega',
      'dinheiro_entrega',
      'pagamento_retirada',
    ],
    totalCents: 5000,
    nowMs: Date.parse('2026-11-29T15:00:00Z'),
    ...overrides,
  }
}

describe('checkout validation & payment rules', () => {
  it('validates a complete delivery order with Pix Online', () => {
    const result = validateCheckoutInput(makeForm(), makeContext())
    expect(result).toEqual({ success: true, scheduledForIso: null })
  })

  it('rejects invalid customer info and invalid delivery address fields', () => {
    const result = validateCheckoutInput(
      makeForm({
        customer_name: 'A',
        customer_phone: '1199',
        customer_email: 'not-an-email',
        delivery_address: {
          street: 'R',
          number: '',
          complement: '',
          neighborhood: 'C',
          city: 'S',
          state: 'SAO',
          zip_code: '123',
          reference: '',
        },
      }),
      makeContext(),
    )

    expect(result.success).toBe(false)
    if (!result.success) {
      expect(result.errors.customer_name).toBeTruthy()
      expect(result.errors.customer_phone).toBeTruthy()
      expect(result.errors.customer_email).toBeTruthy()
      expect(result.errors['delivery_address.street']).toBeTruthy()
      expect(result.errors['delivery_address.number']).toBeTruthy()
      expect(result.errors['delivery_address.state']).toBeTruthy()
      expect(result.errors['delivery_address.zip_code']).toBeTruthy()
    }
  })

  it('enforces delivery vs pickup payment method compatibility', () => {
    expect(isPaymentMethodCompatible('entrega', 'pagamento_retirada')).toBe(false)
    expect(isPaymentMethodCompatible('entrega', 'pix_online')).toBe(true)
    expect(isPaymentMethodCompatible('retirada', 'cartao_entrega')).toBe(false)
    expect(isPaymentMethodCompatible('retirada', 'dinheiro_entrega')).toBe(false)
    expect(isPaymentMethodCompatible('retirada', 'pagamento_retirada')).toBe(true)

    expect(
      filterPaymentMethodsForOrderType(
        ['pix_online', 'cartao_entrega', 'dinheiro_entrega', 'pagamento_retirada'],
        'retirada',
      ),
    ).toEqual(['pix_online', 'pagamento_retirada'])

    const deliveryWithPickupPay = validateCheckoutInput(
      makeForm({ type: 'entrega', payment_method: 'pagamento_retirada' }),
      makeContext(),
    )
    expect(deliveryWithPickupPay.success).toBe(false)
    if (!deliveryWithPickupPay.success) {
      expect(deliveryWithPickupPay.errors.payment_method).toBeTruthy()
    }

    const pickupWithCardDelivery = validateCheckoutInput(
      makeForm({ type: 'retirada', payment_method: 'cartao_entrega' }),
      makeContext(),
    )
    expect(pickupWithCardDelivery.success).toBe(false)
    if (!pickupWithCardDelivery.success) {
      expect(pickupWithCardDelivery.errors.payment_method).toBeTruthy()
    }
  })

  it('validates cash change_for_cents >= totalCents', () => {
    const tooLow = validateCheckoutInput(
      makeForm({
        payment_method: 'dinheiro_entrega',
        change_for_cents: 4500,
      }),
      makeContext({ totalCents: 5000 }),
    )
    expect(tooLow.success).toBe(false)
    if (!tooLow.success) {
      expect(tooLow.errors.change_for_cents).toContain('maior ou igual')
    }

    const exact = validateCheckoutInput(
      makeForm({
        payment_method: 'dinheiro_entrega',
        change_for_cents: 5000,
      }),
      makeContext({ totalCents: 5000 }),
    )
    expect(exact.success).toBe(true)
  })

  it('enforces closed-store scheduling gate and rejects past timestamps', () => {
    const blocked = validateCheckoutInput(
      makeForm(),
      makeContext({ isOpenNow: false, allowScheduling: false }),
    )
    expect(blocked.success).toBe(false)
    if (!blocked.success) {
      expect(blocked.errors.scheduled_for).toContain('não está aceitando')
    }

    const missingSchedule = validateCheckoutInput(
      makeForm({ scheduled_for: '' }),
      makeContext({ isOpenNow: false, allowScheduling: true }),
    )
    expect(missingSchedule.success).toBe(false)
    if (!missingSchedule.success) {
      expect(missingSchedule.errors.scheduled_for).toBeTruthy()
    }

    // 2026-11-29T11:00 in Sao Paulo = 14:00Z, which is before nowMs (15:00Z)
    const pastSchedule = validateCheckoutInput(
      makeForm({ scheduled_for: '2026-11-29T11:00' }),
      makeContext({
        isOpenNow: false,
        allowScheduling: true,
        nowMs: Date.parse('2026-11-29T15:00:00Z'),
      }),
    )
    expect(pastSchedule.success).toBe(false)
    if (!pastSchedule.success) {
      expect(pastSchedule.errors.scheduled_for).toContain('posterior')
    }

    // 2026-11-29T14:00 in Sao Paulo = 17:00Z, which is after nowMs (15:00Z)
    const futureSchedule = validateCheckoutInput(
      makeForm({ scheduled_for: '2026-11-29T14:00' }),
      makeContext({
        isOpenNow: false,
        allowScheduling: true,
        nowMs: Date.parse('2026-11-29T15:00:00Z'),
      }),
    )
    expect(futureSchedule).toEqual({
      success: true,
      scheduledForIso: '2026-11-29T17:00:00.000Z',
    })
    expect(parseScheduledForToIso('2026-11-29T14:00')).toBe('2026-11-29T17:00:00.000Z')
  })
})

describe('idempotency key stability & reset', () => {
  it('keeps the same key across retries for unchanged cart and rotates on cart changes', () => {
    const itemsA = [
      { productVariantId: 'var-b', quantity: 1, notes: 'sem nozes' },
      { productVariantId: 'var-a', quantity: 2, notes: '  ' },
    ]
    const itemsReordered = [
      { productVariantId: 'var-a', quantity: 2, notes: '' },
      { productVariantId: 'var-b', quantity: 1, notes: ' sem nozes ' },
    ]

    expect(buildCartFingerprint(itemsA)).toBe(buildCartFingerprint(itemsReordered))

    const first = resolveOrderIdempotencyKey(null, itemsA)
    expect(first.key.length).toBeGreaterThanOrEqual(8)

    const retry = resolveOrderIdempotencyKey(first, itemsReordered)
    expect(retry.key).toBe(first.key)

    const changedQty = resolveOrderIdempotencyKey(first, [
      { productVariantId: 'var-a', quantity: 3, notes: '' },
      { productVariantId: 'var-b', quantity: 1, notes: 'sem nozes' },
    ])
    expect(changedQty.key).not.toBe(first.key)
  })
})
