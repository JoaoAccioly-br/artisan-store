import { describe, expect, it } from 'vitest'
import {
  digitsToCents,
  formatBRL,
  formatDateTimeBR,
  formatElapsedMinutes,
  formatTimeBR,
  getElapsedMinutes,
  orderOriginLabel,
  orderStatusLabel,
  orderTypeLabel,
  parseBRLToCents,
  paymentMethodLabel,
  paymentStatusLabel,
  userRoleLabel,
} from '@/utils/format'

describe('formatBRL', () => {
  it('formats zero, small cents, negative values, and large integer cents without float drift', () => {
    expect(formatBRL(0)).toBe('R$ 0,00')
    expect(formatBRL(5)).toBe('R$ 0,05')
    expect(formatBRL(2990)).toBe('R$ 29,90')
    expect(formatBRL(123456)).toBe('R$ 1.234,56')
    expect(formatBRL(100000000)).toBe('R$ 1.000.000,00')
    expect(formatBRL(-450)).toBe('-R$ 4,50')
    expect(formatBRL(-123456)).toBe('-R$ 1.234,56')
    expect(formatBRL(Number.NaN)).toBe('R$ 0,00')
  })
})

describe('digitsToCents & parseBRLToCents', () => {
  it('parses digits and formatted BRL strings into exact integer cents', () => {
    expect(digitsToCents('')).toBe(0)
    expect(digitsToCents('R$ 0,00')).toBe(0)
    expect(digitsToCents('R$ 12,34')).toBe(1234)
    expect(digitsToCents('abc99def')).toBe(99)

    expect(parseBRLToCents('R$ 1.234,56')).toBe(123456)
    expect(parseBRLToCents('19.99')).toBe(1999)
    expect(parseBRLToCents('0,1')).toBe(10)
    expect(parseBRLToCents('42')).toBe(4200)
    expect(parseBRLToCents('-15,25')).toBe(-1525)
    expect(parseBRLToCents('1.234')).toBe(123400)
    expect(parseBRLToCents('1.234.567')).toBe(123456700)
    expect(parseBRLToCents('')).toBe(0)
  })
})

describe('America/Sao_Paulo dates & elapsed helpers', () => {
  it('formats UTC timestamps in America/Sao_Paulo timezone', () => {
    // 2026-11-29T18:30:00Z -> 15:30 in America/Sao_Paulo (-03:00)
    const utcIso = '2026-11-29T18:30:00Z'
    expect(formatDateTimeBR(utcIso)).toBe('29/11/2026, 15:30')
    expect(formatTimeBR(utcIso)).toBe('15:30')
    expect(formatDateTimeBR('invalid-date')).toBe('—')
    expect(formatTimeBR('invalid-date')).toBe('—')
  })

  it('computes and formats elapsed minutes cleanly', () => {
    const base = Date.UTC(2026, 10, 29, 15, 0, 0)
    expect(getElapsedMinutes('2026-11-29T15:05:00Z', base)).toBe(0)
    expect(formatElapsedMinutes('2026-11-29T14:59:30Z', base)).toBe('Agora')
    expect(formatElapsedMinutes('2026-11-29T14:42:00Z', base)).toBe('18 min')
    expect(formatElapsedMinutes('2026-11-29T13:00:00Z', base)).toBe('2h')
    expect(formatElapsedMinutes('2026-11-29T13:45:00Z', base)).toBe('1h 15m')
  })
})

describe('domain pt-BR labels', () => {
  it('maps status, origin, type, payment, and user role labels', () => {
    expect(orderStatusLabel('novo')).toBe('Novo')
    expect(orderStatusLabel('em_preparo')).toBe('Em Preparo')
    expect(orderStatusLabel('saiu_para_entrega')).toBe('Saiu p/ Entrega')
    expect(orderOriginLabel('balcao')).toBe('Balcão')
    expect(orderOriginLabel('web')).toBe('Loja Online')
    expect(orderTypeLabel('entrega')).toBe('Entrega')
    expect(orderTypeLabel('retirada')).toBe('Retirada')
    expect(paymentMethodLabel('dinheiro_entrega')).toBe('Dinheiro na Entrega')
    expect(paymentStatusLabel('pago')).toBe('Pago')
    expect(userRoleLabel('cozinha')).toBe('Cozinha')
    expect(orderStatusLabel('unknown_status')).toBe('unknown_status')
  })
})
