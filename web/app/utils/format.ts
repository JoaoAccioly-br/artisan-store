import type { components } from '~/types/api'

export type OrderStatus = components['schemas']['OrderStatus']
export type OrderType = components['schemas']['OrderType']
export type PaymentMethod = components['schemas']['PaymentMethod']
export type PaymentStatus = components['schemas']['PaymentStatus']
export type PaymentRecordStatus = components['schemas']['PaymentRecordStatus']
export type DeliveryStatus = components['schemas']['DeliveryStatus']
export type ServiceType = components['schemas']['ServiceType']
export type OpeningHours = components['schemas']['OpeningHours']
export type WeekdayKey = keyof OpeningHours

const saoPauloDateTimeFmt = new Intl.DateTimeFormat('pt-BR', {
  timeZone: 'America/Sao_Paulo',
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

const saoPauloDateFmt = new Intl.DateTimeFormat('pt-BR', {
  timeZone: 'America/Sao_Paulo',
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
})

const saoPauloTimeFmt = new Intl.DateTimeFormat('pt-BR', {
  timeZone: 'America/Sao_Paulo',
  hour: '2-digit',
  minute: '2-digit',
})

/**
 * Formata um valor inteiro em centavos para moeda BRL (ex.: "R$ 29,90") sem aritmética de ponto flutuante.
 */
export function formatBRL(cents: number): string {
  const safe = Number.isFinite(cents) ? Math.trunc(cents) : 0
  const negative = safe < 0
  const abs = Math.abs(safe)

  const reais = Math.trunc(abs / 100)
  const centavos = abs % 100

  const reaisStr = String(reais)
  let grouped = ''
  for (let i = 0; i < reaisStr.length; i += 1) {
    if (i > 0 && (reaisStr.length - i) % 3 === 0) {
      grouped += '.'
    }
    grouped += reaisStr.charAt(i)
  }

  const formatted = `R$ ${grouped},${String(centavos).padStart(2, '0')}`
  return negative ? `-${formatted}` : formatted
}

/**
 * Extrai apenas dígitos de uma string de entrada e converte diretamente para centavos inteiros.
 */
export function digitsToCents(raw: string): number {
  const digits = raw.replace(/\D/g, '')
  if (!digits) return 0
  const parsed = Number.parseInt(digits, 10)
  if (!Number.isSafeInteger(parsed)) return 0
  return parsed
}

/**
 * Converte uma string monetária brasileira/decimal (ex.: "R$ 1.234,56", "1.234", "19.99", "12,50")
 * em centavos inteiros sem usar aritmética de ponto flutuante.
 */
export function parseBRLToCents(raw: string): number {
  const trimmed = raw.replace(/[^\d.,-]/g, '').trim()
  if (!trimmed) return 0

  const negative = trimmed.startsWith('-')
  const unsigned = trimmed.replace(/-/g, '')
  const lastComma = unsigned.lastIndexOf(',')
  const lastDot = unsigned.lastIndexOf('.')
  const sepIndex = Math.max(lastComma, lastDot)

  let cents = 0
  if (sepIndex === -1) {
    const wholeDigits = unsigned.replace(/\D/g, '')
    cents = wholeDigits ? Number.parseInt(wholeDigits, 10) * 100 : 0
  } else {
    const intPart = unsigned.slice(0, sepIndex).replace(/\D/g, '')
    const fracRaw = unsigned.slice(sepIndex + 1).replace(/\D/g, '')
    if (lastComma === -1 && (unsigned.indexOf('.') !== lastDot || fracRaw.length === 3)) {
      // Pontos sem vírgula com 3 dígitos finais ou múltiplos pontos são separadores de milhar (ex.: "1.234", "1.234.567").
      const whole = unsigned.replace(/\D/g, '')
      cents = whole ? Number.parseInt(whole, 10) * 100 : 0
    } else {
      const wholeVal = intPart ? Number.parseInt(intPart, 10) : 0
      const fracPadded = fracRaw.slice(0, 2).padEnd(2, '0')
      const fracVal = fracPadded ? Number.parseInt(fracPadded, 10) : 0
      cents = wholeVal * 100 + fracVal
    }
  }

  if (!Number.isSafeInteger(cents)) return 0
  return negative ? -cents : cents
}

/**
 * Formata data e hora no fuso America/Sao_Paulo (dd/mm/aaaa, hh:mm).
 */
export function formatDateTimeBR(input: string | Date): string {
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return saoPauloDateTimeFmt.format(date)
}

/**
 * Formata apenas a data no fuso America/Sao_Paulo (dd/mm/aaaa).
 */
export function formatDateBR(input: string | Date): string {
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return saoPauloDateFmt.format(date)
}

/**
 * Formata apenas o horário no fuso America/Sao_Paulo (hh:mm).
 */
export function formatTimeBR(input: string | Date): string {
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return saoPauloTimeFmt.format(date)
}

/**
 * Normaliza CEP removendo caracteres não numéricos (limitado a 8 dígitos).
 */
export function normalizeCEPDigits(raw: string): string {
  return raw.replace(/\D/g, '').slice(0, 8)
}

/**
 * Formata CEP no padrão brasileiro 00000-000.
 */
export function formatCEP(raw: string): string {
  const digits = normalizeCEPDigits(raw)
  if (digits.length <= 5) return digits
  return `${digits.slice(0, 5)}-${digits.slice(5)}`
}

/**
 * Normaliza telefone removendo caracteres não numéricos (limitado a 11 dígitos).
 */
export function normalizePhoneDigits(raw: string): string {
  return raw.replace(/\D/g, '').slice(0, 11)
}

/**
 * Formata telefone brasileiro com DDD: (11) 99999-8888 ou (11) 3333-4444.
 */
export function formatPhoneBR(raw: string): string {
  const digits = normalizePhoneDigits(raw)
  if (!digits) return ''
  if (digits.length <= 2) return `(${digits}`
  if (digits.length <= 6) return `(${digits.slice(0, 2)}) ${digits.slice(2)}`
  if (digits.length <= 10) {
    return `(${digits.slice(0, 2)}) ${digits.slice(2, 6)}-${digits.slice(6)}`
  }
  return `(${digits.slice(0, 2)}) ${digits.slice(2, 7)}-${digits.slice(7)}`
}

const ORDER_STATUS_LABELS: Record<OrderStatus, string> = {
  novo: 'Novo',
  confirmado: 'Confirmado',
  em_preparo: 'Em Preparo',
  pronto: 'Pronto',
  saiu_para_entrega: 'Saiu p/ Entrega',
  entregue: 'Entregue',
  retirado: 'Retirado',
  cancelado: 'Cancelado',
}

export function orderStatusLabel(status: OrderStatus | string): string {
  return ORDER_STATUS_LABELS[status as OrderStatus] ?? status
}

const DELIVERY_STATUS_LABELS: Record<DeliveryStatus, string> = {
  pendente: 'Pendente',
  atribuida: 'Entregador Atribuído',
  em_rota: 'Em Rota',
  entregue: 'Entregue',
  falhou: 'Falha na Entrega',
}

export function deliveryStatusLabel(status: DeliveryStatus | string): string {
  return DELIVERY_STATUS_LABELS[status as DeliveryStatus] ?? status
}

const PAYMENT_METHOD_LABELS: Record<PaymentMethod, string> = {
  pix_online: 'Pix Online',
  cartao_entrega: 'Cartão na Entrega',
  dinheiro_entrega: 'Dinheiro na Entrega',
  pagamento_retirada: 'Pagamento na Retirada',
}

export function paymentMethodLabel(method: PaymentMethod | string): string {
  return PAYMENT_METHOD_LABELS[method as PaymentMethod] ?? method
}

const PAYMENT_STATUS_LABELS: Record<PaymentStatus | PaymentRecordStatus, string> = {
  pendente: 'Pendente',
  pago: 'Pago',
  reembolsado: 'Reembolsado',
  estornado: 'Estornado',
  expirado: 'Expirado',
}

export function paymentStatusLabel(status: PaymentStatus | PaymentRecordStatus | string): string {
  return PAYMENT_STATUS_LABELS[status as PaymentStatus | PaymentRecordStatus] ?? status
}

const SERVICE_TYPE_LABELS: Record<ServiceType, string> = {
  pronta_entrega: 'Pronta Entrega',
  sob_encomenda: 'Sob Encomenda',
}

export function serviceTypeLabel(type: ServiceType | string): string {
  return SERVICE_TYPE_LABELS[type as ServiceType] ?? type
}

const ORDER_TYPE_LABELS: Record<OrderType, string> = {
  entrega: 'Entrega',
  retirada: 'Retirada',
}

export function orderTypeLabel(type: OrderType | string): string {
  return ORDER_TYPE_LABELS[type as OrderType] ?? type
}

const WEEKDAY_LABELS: Record<WeekdayKey, string> = {
  monday: 'Segunda-feira',
  tuesday: 'Terça-feira',
  wednesday: 'Quarta-feira',
  thursday: 'Quinta-feira',
  friday: 'Sexta-feira',
  saturday: 'Sábado',
  sunday: 'Domingo',
}

export const WEEKDAY_ORDER: WeekdayKey[] = [
  'monday',
  'tuesday',
  'wednesday',
  'thursday',
  'friday',
  'saturday',
  'sunday',
]

export function weekdayLabel(day: WeekdayKey | string): string {
  return WEEKDAY_LABELS[day as WeekdayKey] ?? day
}
