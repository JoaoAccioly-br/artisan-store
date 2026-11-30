import type { components } from '@/types/api'

export type OrderStatus = components['schemas']['OrderStatus']
export type OrderOrigin = components['schemas']['OrderOrigin']
export type OrderType = components['schemas']['OrderType']
export type PaymentMethod = components['schemas']['PaymentMethod']
export type PaymentStatus = components['schemas']['PaymentStatus']
export type UserRole = components['schemas']['UserRole']
export type DeliveryStatus = components['schemas']['DeliveryStatus']
export type StockMovementType = components['schemas']['StockMovementType']
export type MaterialBaseUnit = components['schemas']['MaterialBaseUnit']

const saoPauloDateTimeFmt = new Intl.DateTimeFormat('pt-BR', {
  timeZone: 'America/Sao_Paulo',
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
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
 * Converte uma string monetária brasileira/decimal (ex.: "R$ 1.234,56", "19.99", "0,1")
 * em centavos inteiros sem usar floats.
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

export function formatDateTimeBR(input: string | Date): string {
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return saoPauloDateTimeFmt.format(date)
}

export function formatTimeBR(input: string | Date): string {
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return saoPauloTimeFmt.format(date)
}

export function getElapsedMinutes(iso: string, nowMs: number = Date.now()): number {
  const createdMs = new Date(iso).getTime()
  if (Number.isNaN(createdMs)) return 0
  return Math.max(0, Math.floor((nowMs - createdMs) / 60_000))
}

export function formatElapsedMinutes(iso: string, nowMs: number = Date.now()): string {
  const mins = getElapsedMinutes(iso, nowMs)
  if (mins < 1) return 'Agora'
  if (mins < 60) return `${mins} min`
  const hours = Math.floor(mins / 60)
  const rem = mins % 60
  return rem > 0 ? `${hours}h ${rem}m` : `${hours}h`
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

const ORDER_ORIGIN_LABELS: Record<OrderOrigin, string> = {
  web: 'Loja Online',
  balcao: 'Balcão',
  telefone: 'Telefone',
  whatsapp: 'WhatsApp',
}

export function orderOriginLabel(origin: OrderOrigin | string): string {
  return ORDER_ORIGIN_LABELS[origin as OrderOrigin] ?? origin
}

const ORDER_TYPE_LABELS: Record<OrderType, string> = {
  entrega: 'Entrega',
  retirada: 'Retirada',
}

export function orderTypeLabel(type: OrderType | string): string {
  return ORDER_TYPE_LABELS[type as OrderType] ?? type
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

const PAYMENT_STATUS_LABELS: Record<PaymentStatus, string> = {
  pendente: 'Pendente',
  pago: 'Pago',
  reembolsado: 'Reembolsado',
  expirado: 'Expirado',
}

export function paymentStatusLabel(status: PaymentStatus | string): string {
  return PAYMENT_STATUS_LABELS[status as PaymentStatus] ?? status
}

const USER_ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Administrador',
  atendente: 'Atendente',
  cozinha: 'Cozinha',
  entregador: 'Entregador',
}

export function userRoleLabel(role: UserRole | string): string {
  return USER_ROLE_LABELS[role as UserRole] ?? role
}

const DELIVERY_STATUS_LABELS: Record<DeliveryStatus, string> = {
  pendente: 'Pendente',
  atribuida: 'Atribuída',
  em_rota: 'Em Rota',
  entregue: 'Entregue',
  falhou: 'Falhou',
}

export function deliveryStatusLabel(status: DeliveryStatus | string): string {
  return DELIVERY_STATUS_LABELS[status as DeliveryStatus] ?? status
}

const STOCK_MOVEMENT_LABELS: Record<StockMovementType, string> = {
  entrada_compra: 'Entrada (Compra)',
  saida_producao: 'Saída (Produção)',
  entrada_producao: 'Entrada (Produção)',
  saida_pedido: 'Saída (Pedido)',
  estorno_cancelamento: 'Estorno (Cancelamento)',
  ajuste: 'Ajuste',
  perda: 'Perda / Descarte',
}

export function stockMovementTypeLabel(type: StockMovementType | string): string {
  return STOCK_MOVEMENT_LABELS[type as StockMovementType] ?? type
}

/**
 * Formata uma quantidade em milésimos (1000 = 1 unidade base) de forma legível em pt-BR (ex.: kg/L para >= 1000g/ml).
 */
export function formatMilliQuantity(milli: number, baseUnit: MaterialBaseUnit | string): string {
  const safe = Number.isFinite(milli) ? Math.trunc(milli) : 0
  const negative = safe < 0
  const abs = Math.abs(safe)
  const prefix = negative ? '-' : ''

  if ((baseUnit === 'g' || baseUnit === 'ml') && abs >= 1_000_000) {
    const majorUnit = baseUnit === 'g' ? 'kg' : 'L'
    const whole = Math.trunc(abs / 1_000_000)
    const frac = Math.trunc((abs % 1_000_000) / 1000)
    if (frac === 0) return `${prefix}${whole} ${majorUnit}`
    return `${prefix}${whole},${String(frac).padStart(3, '0').replace(/0+$/, '')} ${majorUnit}`
  }

  const whole = Math.trunc(abs / 1000)
  const frac = abs % 1000
  if (frac === 0) return `${prefix}${whole} ${baseUnit}`
  return `${prefix}${whole},${String(frac).padStart(3, '0').replace(/0+$/, '')} ${baseUnit}`
}

/**
 * Converte string numérica (ex.: "1,5", "2.25", "500") para milésimos inteiros (1000 = 1) sem floats.
 */
export function parseDecimalToMilli(raw: string): number {
  const cleaned = raw.replace(/[^\d.,]/g, '').trim()
  if (!cleaned) return 0

  const lastComma = cleaned.lastIndexOf(',')
  const lastDot = cleaned.lastIndexOf('.')
  const sepIdx = Math.max(lastComma, lastDot)

  if (sepIdx === -1) {
    const whole = Number.parseInt(cleaned.replace(/\D/g, ''), 10)
    return Number.isSafeInteger(whole) ? whole * 1000 : 0
  }

  const intPart = cleaned.slice(0, sepIdx).replace(/\D/g, '')
  const fracRaw = cleaned.slice(sepIdx + 1).replace(/\D/g, '')
  const wholeVal = intPart ? Number.parseInt(intPart, 10) : 0
  const fracVal = Number.parseInt(fracRaw.slice(0, 3).padEnd(3, '0'), 10)
  const total = wholeVal * 1000 + fracVal
  return Number.isSafeInteger(total) ? total : 0
}

/**
 * Formata um inteiro em milésimos (1000 = 1) para edição em campo numérico pt-BR (ex.: 1500 -> "1,5").
 */
export function formatMilliInput(milli: number): string {
  const safe = Number.isFinite(milli) ? Math.max(0, Math.trunc(milli)) : 0
  const whole = Math.trunc(safe / 1000)
  const frac = safe % 1000
  if (frac === 0) return String(whole)
  return `${whole},${String(frac).padStart(3, '0').replace(/0+$/, '')}`
}

/**
 * Formata basis points inteiros (ex.: 4250 -> "42,50%") sem aritmética de ponto flutuante.
 */
export function formatBpsPercent(bps: number): string {
  const safe = Number.isFinite(bps) ? Math.trunc(bps) : 0
  const negative = safe < 0
  const abs = Math.abs(safe)
  const whole = Math.trunc(abs / 100)
  const frac = abs % 100
  return `${negative ? '-' : ''}${whole},${String(frac).padStart(2, '0')}%`
}

/**
 * Formata uma data YYYY-MM-DD ou ISO em dd/mm/aaaa no fuso America/Sao_Paulo.
 */
export function formatDateBR(input: string | Date): string {
  if (typeof input === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(input.trim())) {
    const [y, m, d] = input.trim().split('-')
    return `${d}/${m}/${y}`
  }
  const date = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('pt-BR', {
    timeZone: 'America/Sao_Paulo',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(date)
}
