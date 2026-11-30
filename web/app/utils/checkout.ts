import { z } from 'zod'
import type { OrderType, PaymentMethod } from '~/utils/format'
import { normalizeCEPDigits, normalizePhoneDigits } from '~/utils/format'

export interface CheckoutAddressInput {
  street: string
  number: string
  complement: string
  neighborhood: string
  city: string
  state: string
  zip_code: string
  reference: string
}

export interface CheckoutFormInput {
  type: OrderType
  customer_name: string
  customer_phone: string
  customer_email: string
  delivery_address: CheckoutAddressInput
  payment_method: PaymentMethod
  change_for_cents: number | null
  notes: string
  is_scheduled: boolean
  scheduled_for: string
}

export interface CheckoutValidationContext {
  isOpenNow: boolean
  allowScheduling: boolean
  acceptedPaymentMethods: PaymentMethod[]
  totalCents: number
  nowMs?: number
}

export type CheckoutValidationResult =
  | {
      success: true
      scheduledForIso: string | null
    }
  | {
      success: false
      errors: Record<string, string>
    }

const deliveryAddressSchema = z.object({
  street: z.string().trim().min(2, 'Informe a rua ou avenida (mínimo 2 caracteres).'),
  number: z.string().trim().min(1, 'Informe o número (ou S/N).'),
  complement: z.string().trim(),
  neighborhood: z.string().trim().min(2, 'Informe o bairro.'),
  city: z.string().trim().min(2, 'Informe a cidade.'),
  state: z
    .string()
    .trim()
    .transform((v) => v.toUpperCase())
    .refine((v) => /^[A-Z]{2}$/.test(v), 'Informe a UF com 2 letras (ex.: SP).'),
  zip_code: z
    .string()
    .trim()
    .refine((v) => normalizeCEPDigits(v).length === 8, 'Informe um CEP válido com 8 dígitos.'),
  reference: z.string().trim(),
})

/**
 * Verifica se a forma de pagamento é compatível com o tipo de pedido (entrega ou retirada).
 */
export function isPaymentMethodCompatible(orderType: OrderType, method: PaymentMethod): boolean {
  if (orderType === 'entrega') {
    return method !== 'pagamento_retirada'
  }
  return method === 'pix_online' || method === 'pagamento_retirada'
}

/**
 * Filtra os métodos de pagamento aceitos pela loja conforme o tipo de pedido selecionado.
 */
export function filterPaymentMethodsForOrderType(
  acceptedMethods: PaymentMethod[],
  orderType: OrderType,
): PaymentMethod[] {
  return acceptedMethods.filter((method) => isPaymentMethodCompatible(orderType, method))
}

/**
 * Converte string de data/hora (ISO com fuso ou datetime-local em America/Sao_Paulo) para ISO UTC.
 */
export function parseScheduledForToIso(raw: string): string | null {
  const trimmed = raw.trim()
  if (!trimmed) return null

  const hasTimezone = /(?:Z|[+-]\d{2}:\d{2})$/i.test(trimmed)
  const normalized = hasTimezone
    ? trimmed
    : /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(trimmed)
      ? `${trimmed}:00-03:00`
      : /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}$/.test(trimmed)
        ? `${trimmed}-03:00`
        : trimmed

  const parsed = new Date(normalized)
  if (Number.isNaN(parsed.getTime())) return null
  return parsed.toISOString()
}

/**
 * Valida os dados completos do checkout público aplicando as mesmas regras de negócio da API.
 */
export function validateCheckoutInput(
  input: CheckoutFormInput,
  context: CheckoutValidationContext,
): CheckoutValidationResult {
  const errors: Record<string, string> = {}
  const nowMs = context.nowMs ?? Date.now()

  const baseSchema = z.object({
    type: z.enum(['entrega', 'retirada']),
    customer_name: z.string().trim().min(2, 'Informe seu nome completo (mínimo 2 caracteres).'),
    customer_phone: z
      .string()
      .trim()
      .refine(
        (v) => normalizePhoneDigits(v).length >= 10,
        'Informe um telefone válido com DDD (10 ou 11 dígitos).',
      ),
    customer_email: z
      .string()
      .trim()
      .refine(
        (v) => v === '' || z.string().email().safeParse(v).success,
        'Informe um e-mail válido ou deixe o campo em branco.',
      ),
    payment_method: z.enum([
      'pix_online',
      'cartao_entrega',
      'dinheiro_entrega',
      'pagamento_retirada',
    ]),
  })

  const baseResult = baseSchema.safeParse({
    type: input.type,
    customer_name: input.customer_name,
    customer_phone: input.customer_phone,
    customer_email: input.customer_email,
    payment_method: input.payment_method,
  })

  if (!baseResult.success) {
    for (const issue of baseResult.error.issues) {
      const key = String(issue.path[0] ?? 'form')
      if (!errors[key]) {
        errors[key] = issue.message
      }
    }
  }

  if (input.type === 'entrega') {
    const addrResult = deliveryAddressSchema.safeParse(input.delivery_address)
    if (!addrResult.success) {
      for (const issue of addrResult.error.issues) {
        const field = String(issue.path[0] ?? 'address')
        const key = `delivery_address.${field}`
        if (!errors[key]) {
          errors[key] = issue.message
        }
      }
    }
  }

  if (!context.acceptedPaymentMethods.includes(input.payment_method)) {
    errors.payment_method = 'Esta forma de pagamento não está habilitada no momento.'
  } else if (!isPaymentMethodCompatible(input.type, input.payment_method)) {
    errors.payment_method =
      input.type === 'entrega'
        ? 'Pagamento na retirada não está disponível para pedidos de entrega.'
        : 'Para retirada no local, utilize Pix Online ou Pagamento na Retirada.'
  }

  if (input.payment_method === 'pix_online' && context.totalCents <= 0) {
    errors.payment_method = 'Pagamento via Pix Online exige valor total maior que zero.'
  }

  if (input.change_for_cents !== null) {
    if (input.payment_method !== 'dinheiro_entrega') {
      errors.change_for_cents = 'Troco só pode ser informado para pagamento em dinheiro na entrega.'
    } else if (input.change_for_cents < context.totalCents) {
      errors.change_for_cents = 'O valor para troco deve ser maior ou igual ao total do pedido.'
    }
  }

  let scheduledForIso: string | null = null
  const wantsScheduled = !context.isOpenNow || input.is_scheduled

  if (!context.isOpenNow && !context.allowScheduling) {
    errors.scheduled_for = 'A loja está fechada no momento e não está aceitando pedidos agendados.'
  } else if (wantsScheduled) {
    if (!input.scheduled_for.trim()) {
      errors.scheduled_for = !context.isOpenNow
        ? 'A loja está fechada agora. Escolha uma data e horário futuros para agendar.'
        : 'Selecione uma data e horário para o agendamento.'
    } else {
      const iso = parseScheduledForToIso(input.scheduled_for)
      if (!iso || new Date(iso).getTime() <= nowMs) {
        errors.scheduled_for = 'A data de agendamento deve ser posterior ao momento atual.'
      } else {
        scheduledForIso = iso
      }
    }
  }

  if (Object.keys(errors).length > 0) {
    return { success: false, errors }
  }

  return { success: true, scheduledForIso }
}
