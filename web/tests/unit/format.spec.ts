import { describe, expect, it } from 'vitest'
import {
  deliveryStatusLabel,
  digitsToCents,
  formatBRL,
  formatCEP,
  formatDateBR,
  formatDateTimeBR,
  formatPhoneBR,
  formatTimeBR,
  normalizeCEPDigits,
  normalizePhoneDigits,
  orderStatusLabel,
  orderTypeLabel,
  parseBRLToCents,
  paymentMethodLabel,
  paymentStatusLabel,
  serviceTypeLabel,
  weekdayLabel,
} from '~/utils/format'

describe('formatBRL & currency parsing', () => {
  it('formats integer cents into Brazilian Real without float drift', () => {
    expect(formatBRL(0)).toBe('R$ 0,00')
    expect(formatBRL(5)).toBe('R$ 0,05')
    expect(formatBRL(1999)).toBe('R$ 19,99')
    expect(formatBRL(123456)).toBe('R$ 1.234,56')
    expect(formatBRL(123456789)).toBe('R$ 1.234.567,89')
    expect(formatBRL(-2550)).toBe('-R$ 25,50')
  })

  it('extracts digits into exact integer cents', () => {
    expect(digitsToCents('')).toBe(0)
    expect(digitsToCents('R$ 0,00')).toBe(0)
    expect(digitsToCents('R$ 100,00')).toBe(10000)
    expect(digitsToCents('abc1234def')).toBe(1234)
  })

  it('parses BRL and decimal strings into exact integer cents', () => {
    expect(parseBRLToCents('1.234')).toBe(123400)
    expect(parseBRLToCents('1.234,56')).toBe(123456)
    expect(parseBRLToCents('1.234.567')).toBe(123456700)
    expect(parseBRLToCents('19.99')).toBe(1999)
    expect(parseBRLToCents('R$ 45,90')).toBe(4590)
    expect(parseBRLToCents('50')).toBe(5000)
    expect(parseBRLToCents('12,5')).toBe(1250)
    expect(parseBRLToCents('-10,25')).toBe(-1025)
    expect(parseBRLToCents('')).toBe(0)
  })
})

describe('America/Sao_Paulo date and time formatting', () => {
  it('formats UTC ISO timestamps in America/Sao_Paulo timezone', () => {
    // 2026-07-15T23:30:00Z = 20:30 in Sao Paulo (UTC-3)
    const iso = '2026-07-15T23:30:00Z'
    expect(formatDateBR(iso)).toBe('15/07/2026')
    expect(formatTimeBR(iso)).toBe('20:30')
    expect(formatDateTimeBR(iso)).toContain('15/07/2026')
    expect(formatDateTimeBR(iso)).toContain('20:30')
  })

  it('handles day rollover across UTC midnight in America/Sao_Paulo', () => {
    // 2026-07-16T01:15:00Z = 2026-07-15 22:15 in Sao Paulo
    const iso = '2026-07-16T01:15:00Z'
    expect(formatDateBR(iso)).toBe('15/07/2026')
    expect(formatTimeBR(iso)).toBe('22:15')
  })

  it('returns em-dash for invalid dates', () => {
    expect(formatDateBR('not-a-date')).toBe('—')
    expect(formatTimeBR('invalid')).toBe('—')
    expect(formatDateTimeBR('invalid')).toBe('—')
  })
})

describe('CEP, phone helpers & pt-BR labels', () => {
  it('normalizes and formats CEP to 00000-000', () => {
    expect(normalizeCEPDigits('01001-000abc99')).toBe('01001000')
    expect(formatCEP('01001000')).toBe('01001-000')
    expect(formatCEP('0100')).toBe('0100')
  })

  it('normalizes and formats 10-digit and 11-digit Brazilian phone numbers', () => {
    expect(normalizePhoneDigits('+55 (11) 99999-8888'.replace('+55 ', ''))).toBe('11999998888')
    expect(formatPhoneBR('11999998888')).toBe('(11) 99999-8888')
    expect(formatPhoneBR('1133334444')).toBe('(11) 3333-4444')
    expect(formatPhoneBR('11')).toBe('(11')
    expect(formatPhoneBR('')).toBe('')
  })

  it('maps domain enums to pt-BR labels with safe fallbacks', () => {
    expect(orderStatusLabel('em_preparo')).toBe('Em Preparo')
    expect(orderStatusLabel('saiu_para_entrega')).toBe('Saiu p/ Entrega')
    expect(deliveryStatusLabel('em_rota')).toBe('Em Rota')
    expect(paymentMethodLabel('pix_online')).toBe('Pix Online')
    expect(paymentMethodLabel('dinheiro_entrega')).toBe('Dinheiro na Entrega')
    expect(paymentStatusLabel('pago')).toBe('Pago')
    expect(serviceTypeLabel('pronta_entrega')).toBe('Pronta Entrega')
    expect(serviceTypeLabel('sob_encomenda')).toBe('Sob Encomenda')
    expect(orderTypeLabel('retirada')).toBe('Retirada')
    expect(weekdayLabel('saturday')).toBe('Sábado')
    expect(orderStatusLabel('unknown_status')).toBe('unknown_status')
  })
})
